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

	if got := formatBytes(512); got != "512 o" {
		t.Errorf("got %q, want 512 o", got)
	}
	if got := formatBytes(2048); got != "2.00 Ko" {
		t.Errorf("got %q, want 2.00 Ko", got)
	}
	if got := formatBytes(5 * 1024 * 1024); got != "5.00 Mo" {
		t.Errorf("got %q, want 5.00 Mo", got)
	}

	if got := formatDelta(0, 100); got != "—" {
		t.Errorf("got %q, want —", got)
	}
	if got := formatDelta(100, 100.5); got != "~0.0%" {
		t.Errorf("got %q, want ~0.0%%", got)
	}
	if got := formatDelta(100, 50); !strings.Contains(got, "-50.0%") {
		t.Errorf("got %q, want -50.0%%", got)
	}
	if got := formatDelta(100, 125); !strings.Contains(got, "+25.0%") {
		t.Errorf("got %q, want +25.0%%", got)
	}
}

func TestRunModes(t *testing.T) {
	dir := t.TempDir()

	v1 := writeTempBench(t, dir, "v1.0.0.txt", `
goos: linux
pkg: github.com
BenchmarkEngine_Fast-8      1000   1000.0 ns/op   512 B/op   4 allocs/op
BenchmarkEngine_Fast-8      1000   1200.0 ns/op   512 B/op   4 allocs/op
BenchmarkEngine_Massive-8      1   2000000000 ns/op   10485760 B/op   100 allocs/op
`)

	v2 := writeTempBench(t, dir, "v1.5.0.txt", `
BenchmarkEngine_Fast-8      2000    550.0 ns/op   256 B/op   2 allocs/op
BenchmarkEngine_Massive-8      1   1000000000 ns/op    5242880 B/op    50 allocs/op
BenchmarkEngine_New-8       5000    200.0 ns/op    64 B/op    1 allocs/op
`)

	v3 := writeTempBench(t, dir, "v2.0.0.txt", `
BenchmarkEngine_Fast-8      5000    220.0 ns/op   128 B/op   1 allocs/op
BenchmarkEngine_Massive-8      1    500000000 ns/op    2097152 B/op    10 allocs/op
`)

	t.Run("SingleVersion", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{v1}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		if !strings.Contains(out.String(), "Résultats des benchmarks (`v1.0.0`)") {
			t.Errorf("unexpected output: %s", out.String())
		}
	})

	t.Run("TwoVersions", func(t *testing.T) {
		var out, errBuf bytes.Buffer
		if code := run([]string{v1, v2}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		res := out.String()
		if !strings.Contains(res, "Gains de performance (`v1.0.0` → `v1.5.0`)") || !strings.Contains(res, "*Nouveau*") {
			t.Errorf("unexpected comparison output: %s", res)
		}
	})

	t.Run("MultiVersionsWithHTML", func(t *testing.T) {
		htmlPath := filepath.Join(dir, "report.html")
		var out, errBuf bytes.Buffer
		if code := run([]string{"-html", htmlPath, v1, v2, v3}, &out, &errBuf); code != 0 {
			t.Fatalf("unexpected exit code %d: %s", code, errBuf.String())
		}
		if !strings.Contains(out.String(), "Évolution des performances (v1.0.0 → v1.5.0 → v2.0.0)") {
			t.Errorf("unexpected multi-version output: %s", out.String())
		}
		htmlBytes, err := os.ReadFile(htmlPath)
		if err != nil {
			t.Fatalf("HTML report not created: %v", err)
		}
		if !strings.Contains(string(htmlBytes), `id="bench-data"`) {
			t.Errorf("HTML report missing embedded JSON data")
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

	// 1. Flag invalide -> couvre fs.Parse(args) error
	var out, errBuf bytes.Buffer
	if code := run([]string{"-invalid-flag"}, &out, &errBuf); code != 1 {
		t.Errorf("expected exit code 1 on bad flag, got %d", code)
	}

	// 2. Benchmark supprimé dans v2 -> couvre if !hasNew { continue }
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

	// 3. Erreur json.Marshal (NaN) -> couvre json.Marshal error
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

	// 4. Erreur template.Parse -> couvre template.Parse error
	validPayload := reportPayload{Versions: []string{"v1"}}
	if err := writeReportToCloser(&errCloser{}, "{{invalid", validPayload); err == nil {
		t.Error("expected template.Parse error")
	}

	// 5. Erreur w.Close() -> couvre closeErr != nil && err == nil
	if err := writeReportToCloser(&errCloser{}, "{{.}}", validPayload); err == nil {
		t.Error("expected Close error")
	}

	// 6. Exécution directe de main() -> couvre main()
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
