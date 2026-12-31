package benchmarks

import (
	"bufio"
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func getTargetBinary(b *testing.B) string {
	b.Helper()
	bin := os.Getenv("BIN_PATH")
	if bin == "" {
		b.Fatal("BIN_PATH environment variable must point to the compiled 2g2g binary")
	}
	abs, err := filepath.Abs(bin)
	if err != nil {
		b.Fatal(err)
	}
	return abs
}

type datasetFixture struct {
	globPattern string
	totalBytes  int64
	totalRows   int
	ext         string
}

func buildFixture(b *testing.B, baseDir string, filesCount, rowsPerFile int, ext string) datasetFixture {
	b.Helper()
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		b.Fatal(err)
	}

	var totalBytes int64
	rowID := 0

	for fIdx := range filesCount {
		p := filepath.Join(baseDir, fmt.Sprintf("part_%05d.%s", fIdx, ext))
		f, err := os.Create(p)
		if err != nil {
			b.Fatal(err)
		}
		bw := bufio.NewWriterSize(f, 128*1024)

		if ext == "json" {
			n, _ := bw.WriteString("[\n")
			totalBytes += int64(n)
		}

		for rIdx := range rowsPerFile {
			suffix := "\n"
			if ext == "json" {
				if rIdx < rowsPerFile-1 {
					suffix = ",\n"
				} else {
					suffix = "\n"
				}
			}
			n, err := fmt.Fprintf(bw,
				`{"id":%d,"user":"user_%d","email":"user%d@domain.com","active":%t,"score":%.2f,"amount":%.2f}%s`,
				rowID, rowID, rowID, rowID%3 != 0, float64(rowID%100), float64(15+(rowID%185)), suffix,
			)
			if err != nil {
				b.Fatal(err)
			}
			totalBytes += int64(n)
			rowID++
		}

		if ext == "json" {
			n, _ := bw.WriteString("]\n")
			totalBytes += int64(n)
		}

		if err := bw.Flush(); err != nil {
			b.Fatal(err)
		}
		_ = f.Close()
	}

	return datasetFixture{
		globPattern: filepath.Join(baseDir, "part_*."+ext),
		totalBytes:  totalBytes,
		totalRows:   rowID,
		ext:         ext,
	}
}

type pipelineDef struct {
	name     string
	ext      string
	pipeline string
}

type memProfile struct {
	label  string
	maxMem string // vide = comportement par défaut (aucun flag --max-memory)
}

func buildScenarioYAML(inputGlob, outputFile, pipelineYAML string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "on_error: strict\nfrom:\n  - %q\nto:\n  file: %q\n  aggregate: append\n",
		filepath.ToSlash(inputGlob), filepath.ToSlash(outputFile))
	if pipelineYAML == "" {
		sb.WriteString("  pipeline: []\n")
	} else {
		sb.WriteString("  pipeline:\n")
		sb.WriteString(pipelineYAML)
	}
	return sb.String()
}

func dirSizeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, statErr := d.Info(); statErr == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func envWithTempDir(tempDir string) []string {
	var env []string
	for _, kv := range os.Environ() {
		upper := strings.ToUpper(kv)
		if strings.HasPrefix(upper, "TMP=") || strings.HasPrefix(upper, "TEMP=") || strings.HasPrefix(upper, "TMPDIR=") {
			continue
		}
		env = append(env, kv)
	}
	return append(env, "TMP="+tempDir, "TEMP="+tempDir, "TMPDIR="+tempDir)
}

func runCLIBenchmark(b *testing.B, binPath string, fix datasetFixture, pipe pipelineDef, mem memProfile) {
	b.Helper()
	workDir := b.TempDir()
	cfgPath := filepath.Join(workDir, "pipeline.yaml")
	childTmpDir := filepath.Join(workDir, "child_tmp")
	if err := os.MkdirAll(childTmpDir, 0o755); err != nil {
		b.Fatal(err)
	}
	childEnv := envWithTempDir(childTmpDir)

	probe := exec.Command(binPath, "run", "--help")
	helpOut, _ := probe.CombinedOutput()
	supportsMaxMem := bytes.Contains(helpOut, []byte("max-memory"))

	var maxRSSBytes int64
	var maxDiskBytes int64
	var totalElapsed time.Duration
	var totalCPUTime time.Duration

	b.SetBytes(fix.totalBytes)
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		b.StopTimer()
		iterOut := filepath.Join(workDir, fmt.Sprintf("out_%d.%s", i, fix.ext))
		yamlContent := buildScenarioYAML(fix.globPattern, iterOut, pipe.pipeline)
		if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o644); err != nil {
			b.Fatal(err)
		}

		args := []string{"run", cfgPath}
		if supportsMaxMem && mem.maxMem != "" {
			args = append(args, "--max-memory", mem.maxMem)
		}

		// Goroutine de sondage du pic d'espace disque temporaire (runs MessagePack / spillover)
		var iterPeakDisk atomic.Int64
		stopPoll := make(chan struct{})
		pollDone := make(chan struct{})
		go func() {
			defer close(pollDone)
			ticker := time.NewTicker(25 * time.Millisecond)
			defer ticker.Stop()
			for {
				if sz := dirSizeBytes(childTmpDir); sz > iterPeakDisk.Load() {
					iterPeakDisk.Store(sz)
				}
				select {
				case <-stopPoll:
					if sz := dirSizeBytes(childTmpDir); sz > iterPeakDisk.Load() {
						iterPeakDisk.Store(sz)
					}
					return
				case <-ticker.C:
				}
			}
		}()
		b.StartTimer()

		iterStart := time.Now()
		cmd := exec.Command(binPath, args...)
		cmd.Env = childEnv
		var stderr bytes.Buffer
		cmd.Stderr = &stderr

		rss, err := runAndMeasureRSS(cmd)
		iterElapsed := time.Since(iterStart)

		b.StopTimer()
		close(stopPoll)
		<-pollDone

		if err != nil {
			errMsg := stderr.String()
			status := "UNSUPPORTED"
			if strings.Contains(errMsg, "memory threshold") || strings.Contains(errMsg, "out of memory") || strings.Contains(errMsg, "OOM") {
				status = "OOM_LIMIT"
			}
			fmt.Printf("BENCH_STATUS\t%s\t%s\n", b.Name(), status)
			b.Skipf("%s : %v | %s", status, err, strings.TrimSpace(errMsg))
			return
		}

		totalElapsed += iterElapsed
		if cmd.ProcessState != nil {
			totalCPUTime += cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime()
		}
		if rss > maxRSSBytes {
			maxRSSBytes = rss
		}
		if peak := iterPeakDisk.Load(); peak > maxDiskBytes {
			maxDiskBytes = peak
		}
		_ = os.Remove(iterOut)
		b.StartTimer()
	}
	b.StopTimer()

	rowsPerSec := float64(fix.totalRows*b.N) / totalElapsed.Seconds()
	peakRSSMB := float64(maxRSSBytes) / (1024 * 1024)
	peakDiskMB := float64(maxDiskBytes) / (1024 * 1024)
	cpuPct := 0.0
	if totalElapsed > 0 {
		cpuPct = (totalCPUTime.Seconds() / totalElapsed.Seconds()) * 100
	}

	b.ReportMetric(rowsPerSec, "rows/s")
	b.ReportMetric(peakRSSMB, "rss-MB")
	b.ReportMetric(peakDiskMB, "disk-MB")
	b.ReportMetric(cpuPct, "cpu-pct")
}

func BenchmarkRelease_Matrix(b *testing.B) {
	binPath := getTargetBinary(b)
	rootDir := b.TempDir()

	type topologyScale struct {
		name        string
		filesCount  int
		rowsPerFile int
		heavy       bool
	}

	smallScales := []topologyScale{
		{name: "1k", filesCount: 100, rowsPerFile: 10},
		{name: "10k", filesCount: 1_000, rowsPerFile: 10},
		{name: "100k", filesCount: 2_000, rowsPerFile: 50},
		{name: "1M", filesCount: 5_000, rowsPerFile: 200, heavy: true},
	}

	largeScales := []topologyScale{
		{name: "1k", filesCount: 2, rowsPerFile: 500},
		{name: "10k", filesCount: 4, rowsPerFile: 2_500},
		{name: "100k", filesCount: 4, rowsPerFile: 25_000},
		{name: "1M", filesCount: 4, rowsPerFile: 250_000, heavy: true},
		{name: "4M", filesCount: 4, rowsPerFile: 1_000_000, heavy: true},
	}

	pipelines := []pipelineDef{
		{
			name:     "1_MergeOnly",
			ext:      "json",
			pipeline: "",
		},
		{
			name: "2_Sort",
			ext:  "json",
			pipeline: `    - action: sort
      params:
        field: score
        order: desc
`,
		},
		{
			name: "3_Stream",
			ext:  "jsonl",
			pipeline: `    - action: filter
      params:
        condition: "active == true && score >= 25.0"
    - action: compute
      params:
        field: total_ttc
        expression: "amount * 1.2"
    - action: filter
      params:
        condition: "total_ttc >= 50.0"
`,
		},
	}

	lightMemProfiles := []memProfile{
		{label: "DefaultRAM", maxMem: ""},
	}
	heavyMemProfiles := []memProfile{
		{label: "LowRAM_64MB", maxMem: "64"},
		{label: "DefaultRAM", maxMem: ""},
		{label: "MidRAM_2GB", maxMem: "2048"},
		{label: "FullRAM_10GB", maxMem: "10240"},
	}

	runTopology := func(topoName string, scales []topologyScale) {
		for _, sc := range scales {
			if sc.heavy && testing.Short() {
				continue
			}

			fixByExt := map[string]datasetFixture{
				"json":  buildFixture(b, filepath.Join(rootDir, topoName+"_"+sc.name+"_json"), sc.filesCount, sc.rowsPerFile, "json"),
				"jsonl": buildFixture(b, filepath.Join(rootDir, topoName+"_"+sc.name+"_jsonl"), sc.filesCount, sc.rowsPerFile, "jsonl"),
			}

			memList := lightMemProfiles
			if sc.heavy {
				memList = heavyMemProfiles
			}

			for _, pipe := range pipelines {
				for _, mem := range memList {
					b.Run(fmt.Sprintf("%s/%s/%s_%s", topoName, sc.name, pipe.name, mem.label), func(b *testing.B) {
						runCLIBenchmark(b, binPath, fixByExt[pipe.ext], pipe, mem)
					})
				}
			}
		}
	}

	runTopology("ManySmallFiles", smallScales)
	runTopology("FewLargeFiles", largeScales)
}
