package main

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTempBench(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("failed to write temp bench file: %v", err)
	}
	return p
}

func TestFormatHelpers(t *testing.T) {
	if got := formatDuration(500); got != "500 ns" {
		t.Errorf("got %q, want 500 ns", got)
	}
	if got := formatDuration(2500); got != "2.50 µs" {
		t.Errorf("got %q, want 2.50 µs", got)
	}
	if got := formatDuration(3_500_000); got != "3.50 ms" {
		t.Errorf("got %q, want 3.50 ms", got)
	}
	if got := formatDuration(2_000_000_000); got != "2.00 s" {
		t.Errorf("got %q, want 2.00 s", got)
	}

	if got := formatCellDuration(metricValue{}, false); got != "—" {
		t.Errorf("got %q, want —", got)
	}
	if got := formatCellDuration(metricValue{Status: "OOM_LIMIT"}, true); !strings.Contains(got, "Limite RAM") {
		t.Errorf("got %q, want Limite RAM", got)
	}
	if got := formatCellDuration(metricValue{}, true); got != "—" {
		t.Errorf("got %q, want —", got)
	}

	if got := formatBytes(512); got != "512 o" {
		t.Errorf("got %q, want 512 o", got)
	}
	if got := formatBytes(2048); got != "2.00 Ko" {
		t.Errorf("got %q, want 2.00 Ko", got)
	}
	if got := formatBytes(5 * 1024 * 1024); got != "5.00 Mo" {
		t.Errorf("got %q, want 5.00 Mo", got)
	}

	if got := formatRate(0); got != "—" {
		t.Errorf("got %q, want —", got)
	}
	if got := formatRate(500); got != "500 /s" {
		t.Errorf("got %q, want 500 /s", got)
	}
	if got := formatRate(25_000); got != "25.0 k/s" {
		t.Errorf("got %q, want 25.0 k/s", got)
	}
	if got := formatRate(2_500_000); got != "2.50 M/s" {
		t.Errorf("got %q, want 2.50 M/s", got)
	}

	if got := formatDiskMB(0); got != "0 Mo" {
		t.Errorf("got %q, want 0 Mo", got)
	}
	if got := formatDiskMB(450.5); got != "450.5 Mo" {
		t.Errorf("got %q, want 450.5 Mo", got)
	}
	if got := formatDiskMB(2048); got != "2.00 Go" {
		t.Errorf("got %q, want 2.00 Go", got)
	}

	if got := formatCPUProfile(0); got != "—" {
		t.Errorf("got %q, want —", got)
	}
	if got := formatCPUProfile(50); !strings.Contains(got, "Disque") {
		t.Errorf("got %q, want Disque", got)
	}
	if got := formatCPUProfile(105); !strings.Contains(got, "Mono-cœur") {
		t.Errorf("got %q, want Mono-cœur", got)
	}
	if got := formatCPUProfile(210); !strings.Contains(got, "Multi-cœur") {
		t.Errorf("got %q, want Multi-cœur", got)
	}

	if got := formatDelta(0, 100, false); got != "—" {
		t.Errorf("got %q, want —", got)
	}
	if got := formatDelta(100, 100.5, false); got != "~0.0%" {
		t.Errorf("got %q, want ~0.0%%", got)
	}
	if got := formatDelta(100, 50, false); !strings.Contains(got, "🟢") || !strings.Contains(got, "-50.0%") {
		t.Errorf("got %q, want green -50.0%%", got)
	}
	if got := formatDelta(100, 125, false); !strings.Contains(got, "🔴") || !strings.Contains(got, "+25.0%") {
		t.Errorf("got %q, want red +25.0%%", got)
	}
	if got := formatDelta(100, 150, true); !strings.Contains(got, "🟢") || !strings.Contains(got, "+50.0%") {
		t.Errorf("got %q, want green +50.0%%", got)
	}
	if got := formatDelta(100, 80, true); !strings.Contains(got, "🔴") || !strings.Contains(got, "-20.0%") {
		t.Errorf("got %q, want red -20.0%%", got)
	}
}

func TestRunModes(t *testing.T) {
	dir := t.TempDir()

	v1 := writeTempBench(t, dir, "v1.0.0.txt", `
goos: linux
pkg: github.com
BenchmarkRelease_Matrix/FewLargeFiles/1k/1_MergeOnly-8      1000   1000.0 ns/op   120.5 MB/s   500000 rows/s   42.0 rss-MB   0.0 disk-MB   95.0 cpu-pct   512 B/op   4 allocs/op
BenchmarkRelease_Matrix/FewLargeFiles/1k/1_MergeOnly-8      1000   1200.0 ns/op   110.5 MB/s   450000 rows/s   44.0 rss-MB   0.0 disk-MB  105.0 cpu-pct   512 B/op   4 allocs/op
BENCH_STATUS	BenchmarkRelease_Matrix/FewLargeFiles/4M/2_Sort-8	OOM_LIMIT
`)

	v2 := writeTempBench(t, dir, "v1.5.0.txt", `
BenchmarkRelease_Matrix/FewLargeFiles/1k/1_MergeOnly-8      2000    550.0 ns/op   240.0 MB/s   950000 rows/s   28.0 rss-MB   0.0 disk-MB  110.0 cpu-pct   256 B/op   2 allocs/op
BENCH_STATUS	BenchmarkRelease_Matrix/FewLargeFiles/4M/2_Sort-8	OOM_LIMIT
BenchmarkRelease_Matrix/FewLargeFiles/10k/3_Stream-8        5000    200.0 ns/op   500.0 MB/s  2000000 rows/s   14.0 rss-MB   0.0 disk-MB   98.0 cpu-pct    64 B/op    1 allocs/op
`)

	v3 := writeTempBench(t, dir, "v2.0.0.txt", `
BenchmarkRelease_Matrix/FewLargeFiles/1k/1_MergeOnly-8      5000    220.0 ns/op   480.0 MB/s  1800000 rows/s   15.0 rss-MB   0.0 disk-MB  102.0 cpu-pct   128 B/op   1 allocs/op
BenchmarkRelease_Matrix/FewLargeFiles/4M/2_Sort-8              1    500000000 ns/op   220.0 MB/s   650000 rows/s   62.5 rss-MB  410.0 disk-MB   58.0 cpu-pct   2097152 B/op    10 allocs/op
BenchmarkEngine_Fast-8                                      5000    120.0 ns/op   128 B/op   1 allocs/op
`)

	t.Run("SingleVersion", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{v1}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		res := out.String()
		if !strings.Contains(res, "Résultats des benchmarks (`v1.0.0`)") || !strings.Contains(res, "💥 Limite RAM") || !strings.Contains(res, "Disque Temp.") {
			t.Errorf("unexpected output: %s", res)
		}
	})

	t.Run("TwoVersions", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{v1, v3}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		res := out.String()
		if !strings.Contains(res, "Gains de performance (`v1.0.0` → `v2.0.0`)") || !strings.Contains(res, "🚀 **Débloqué en v2**") || !strings.Contains(res, "410.0 Mo") {
			t.Errorf("unexpected comparison output: %s", res)
		}
	})

	t.Run("TwoVersionsNewBench", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{v1, v2}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		if !strings.Contains(out.String(), "*Nouveau*") {
			t.Errorf("expected *Nouveau* in output: %s", out.String())
		}
	})

	t.Run("MultiVersionsWithHTML", func(t *testing.T) {
		htmlPath := filepath.Join(dir, "report.html")
		var out, errBuf bytes.Buffer
		if code := run([]string{"-html", htmlPath, v1, v2, v3}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		res := out.String()
		if !strings.Contains(res, "Évolution des performances (v1.0.0 → v1.5.0 → v2.0.0)") || !strings.Contains(res, "🚀 **Débloqué en v2**") {
			t.Errorf("unexpected multi-version output: %s", res)
		}
		htmlBytes, err := os.ReadFile(htmlPath)
		if err != nil {
			t.Fatalf("HTML report not created: %v", err)
		}
		htmlStr := string(htmlBytes)
		if !strings.Contains(htmlStr, `data-cat="all_cli"`) || !strings.Contains(htmlStr, `data-cat="micro"`) || !strings.Contains(htmlStr, `id="topoSelect"`) {
			t.Errorf("HTML report missing expected tabs or topology selector")
		}
	})

	t.Run("Errors", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{}, &out, &errBuf); code == 0 {
			t.Error("expected non-zero exit code when no args provided")
		}
		if code := run([]string{filepath.Join(dir, "missing.txt")}, &out, &errBuf); code == 0 {
			t.Error("expected non-zero exit code for missing file")
		}
		if code := run([]string{"-html", filepath.Join(dir, "no-such-dir", "out.html"), v1}, &out, &errBuf); code == 0 {
			t.Error("expected non-zero exit code when HTML output path is invalid")
		}
	})
}

type errCloser struct {
	bytes.Buffer
}

func (e *errCloser) Close() error {
	return errors.New("simulated close error")
}

func TestEdgeCasesAndFullCoverage(t *testing.T) {
	dir := t.TempDir()

	var out, errBuf bytes.Buffer
	if code := run([]string{"-invalid-flag"}, &out, &errBuf); code != 1 {
		t.Errorf("expected exit code 1 on bad flag, got %d", code)
	}

	v1 := writeTempBench(t, dir, "v1.txt", `
BenchmarkKeep-8      1000   100.0 ns/op   16 B/op   1 allocs/op
BenchmarkRemoved-8   1000   200.0 ns/op   32 B/op   2 allocs/op
`)
	v2 := writeTempBench(t, dir, "v2.txt", `
BenchmarkKeep-8      1000    90.0 ns/op   16 B/op   1 allocs/op
`)
	out.Reset()
	if code := run([]string{v1, v2}, &out, &errBuf); code != 0 {
		t.Fatalf("unexpected error: %s", errBuf.String())
	}
	if strings.Contains(out.String(), "Removed") {
		t.Errorf("expected Removed benchmark to be skipped in 2-version diff")
	}

	vUnsupported := writeTempBench(t, dir, "v_unsup.txt", `
BENCH_STATUS	BenchmarkOnlyUnsup-8	UNSUPPORTED
`)
	out.Reset()
	if code := run([]string{v1, v2, vUnsupported}, &out, &errBuf); code != 0 {
		t.Fatalf("unexpected error: %s", errBuf.String())
	}
	if !strings.Contains(out.String(), "*N/A*") {
		t.Errorf("expected *N/A* when last version has no valid metric: %s", out.String())
	}

	if name, val, ok := parseBenchLine("BenchmarkMalformed-8   10   not-a-number unit   250.0 ns/op"); !ok || name != "BenchmarkMalformed" || val.NsOp != 250.0 {
		t.Errorf("unexpected parse result on malformed field: name=%q, val=%+v, ok=%v", name, val, ok)
	}

	badPayload := reportPayload{
		Versions: []string{"v1"},
		Metrics: []benchEntry{{
			Name:   "NaNBench",
			Values: map[string]metricValue{"v1": {NsOp: math.NaN()}},
		}},
	}
	if err := writeReportToCloser(&errCloser{}, "{{.}}", badPayload); err == nil {
		t.Error("expected json.Marshal error for NaN")
	}

	validPayload := reportPayload{Versions: []string{"v1"}}
	if err := writeReportToCloser(&errCloser{}, "{{invalid", validPayload); err == nil {
		t.Error("expected template.Parse error")
	}
	if err := writeReportToCloser(&errCloser{}, "{{.}}", validPayload); err == nil {
		t.Error("expected Close error")
	}

	origArgs := os.Args
	origExit := exitFunc
	defer func() {
		os.Args = origArgs
		exitFunc = origExit
	}()

	var exitCode int
	exitFunc = func(code int) { exitCode = code }
	os.Args = []string{"benchmd", v1}
	main()
	if exitCode != 0 {
		t.Errorf("expected main() to exit with 0, got %d", exitCode)
	}
}
