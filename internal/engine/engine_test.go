package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/config"
	"github.com/ysamu-dev/2g2g/v2/internal/format"
	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

const testDefaultMem = 256 * 1024 * 1024

func TestEngineEndToEndNTo1(t *testing.T) {
	tmpDir := t.TempDir()

	src1 := filepath.Join(tmpDir, "users_1.json")
	src2 := filepath.Join(tmpDir, "users_2.yaml")
	outFile := filepath.Join(tmpDir, "out", "merged.json")

	_ = os.WriteFile(src1, []byte(`[{"name": "Charlie"}, {"name": "Alice"}]`), 0o644)
	_ = os.WriteFile(src2, []byte("- name: Bob\n"), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{filepath.Join(tmpDir, "users_*")}},
		To: config.ToConfig{
			File:      outFile,
			Aggregate: "append",
			Pipeline: []config.StepConfig{
				{
					Action: "sort",
					Params: map[string]any{"field": "name", "order": "asc"},
				},
			},
		},
	}

	if err := Run(cfg, Options{DryRun: false, MaxMemory: testDefaultMem, Verbose: true}); err != nil {
		t.Fatalf("engine execution failure : %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("output file not created: %v", err)
	}

	res, err := format.Parse(".json", rawOut)
	if err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if len(res) != 3 {
		t.Fatalf("3 items expected, got %d", len(res))
	}
	if res[0]["name"] != "Alice" || res[1]["name"] != "Bob" || res[2]["name"] != "Charlie" {
		t.Errorf("incorrect sorting: %+v", res)
	}
}

func TestEngineCSVCustomDelimiters(t *testing.T) {
	tmpDir := t.TempDir()
	srcCSV := filepath.Join(tmpDir, "in.csv")
	outCSV := filepath.Join(tmpDir, "out.csv")

	_ = os.WriteFile(srcCSV, []byte("name;city\nAlice;Paris\n"), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{srcCSV}, Delimiter: ";"},
		To:      config.ToConfig{File: outCSV, Delimiter: "|"},
	}

	if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err != nil {
		t.Fatalf("CSV delimiter conversion failed: %v", err)
	}

	got, err := os.ReadFile(outCSV)
	if err != nil || string(got) != "city|name\nParis|Alice\n" {
		t.Errorf("unexpected delimited CSV output: err=%v out=%q", err, string(got))
	}
}

func TestEngineDryRunDoesNotWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "data.json")
	outFile := filepath.Join(tmpDir, "should_not_exist.json")

	_ = os.WriteFile(src, []byte(`[{"id": 1}]`), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{src}},
		To:      config.ToConfig{File: outFile},
	}

	if err := Run(cfg, Options{DryRun: true, MaxMemory: testDefaultMem, Verbose: true}); err != nil {
		t.Fatalf("dry-run failed: %v", err)
	}

	if _, err := os.Stat(outFile); !os.IsNotExist(err) {
		t.Error("no output file should be created in --dry-run mode")
	}
}

func TestEngineOnErrorTolerantVsStrict(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "1_valid.json")
	brokenSrc := filepath.Join(tmpDir, "2_broken.json")
	subDir := filepath.Join(tmpDir, "3_subdir")
	outFile := filepath.Join(tmpDir, "out.json")

	_ = os.WriteFile(validSrc, []byte(`[{"name": "Alice"}]`), 0o644)
	_ = os.WriteFile(brokenSrc, []byte(`{invalid json`), 0o644)
	_ = os.Mkdir(subDir, 0o755)

	// 1. Mode strict sur erreur de lecture (répertoire)
	strictReadCfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{subDir}},
		To:      config.ToConfig{File: outFile},
	}
	if err := Run(strictReadCfg, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("'strict' mode should have failed when reading a directory")
	}

	// 2. Mode strict sur erreur de parsing JSON
	strictParseCfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{validSrc, brokenSrc}},
		To:      config.ToConfig{File: outFile},
	}
	if err := Run(strictParseCfg, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("'strict' mode should have failed on an invalid JSON file")
	}

	// 3. Mode tolerant : ignore le répertoire illisible ET le fichier cassé
	tolerantCfg := &config.Config{
		OnError: "tolerant",
		From:    config.FromConfig{Files: []string{validSrc, subDir, brokenSrc}},
		To:      config.ToConfig{File: outFile},
	}
	if err := Run(tolerantCfg, Options{MaxMemory: testDefaultMem}); err != nil {
		t.Fatalf("the 'tolerant' mode should not have failed: %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("missing output file in tolerant mode: %v", err)
	}
	res, _ := format.Parse(".json", rawOut)
	if len(res) != 1 || res[0]["name"] != "Alice" {
		t.Errorf("expected only Alice, got: %+v", res)
	}
}

func TestEngineErrors(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "valid.json")
	_ = os.WriteFile(validSrc, []byte(`[{"id": 1}]`), 0o644)

	t.Run("invalid glob pattern", func(t *testing.T) {
		cfg := &config.Config{
			From: config.FromConfig{Files: []string{"[unclosed-glob"}},
			To:   config.ToConfig{File: filepath.Join(tmpDir, "out.json")},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "invalid glob pattern") {
			t.Errorf("expected invalid glob error, got: %v", err)
		}
	})

	t.Run("automatic disk spill when memory budget is exceeded", func(t *testing.T) {
		outSpill := filepath.Join(tmpDir, "out_spill.json")
		cfg := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To:   config.ToConfig{File: outSpill},
		}
		// Budget minuscule (100 octets) -> bascule automatiquement sur TempFileStore MessagePack
		if err := Run(cfg, Options{MaxMemory: 100, Verbose: true}); err != nil {
			t.Fatalf("expected pipeline to succeed via disk spill, got error: %v", err)
		}
		rawOut, err := os.ReadFile(outSpill)
		if err != nil {
			t.Fatalf("expected output file after disk spill: %v", err)
		}
		res, err := format.Parse(".json", rawOut)
		if err != nil || len(res) != 1 {
			t.Fatalf("unexpected output after disk spill: res=%+v err=%v", res, err)
		}
	})

	t.Run("spill to disk failure returns error", func(t *testing.T) {
		origNewStore := newStore
		t.Cleanup(func() { newStore = origNewStore })

		newStore = func(maxMemory uint64) engineStore {
			hs := store.NewHybridStore(maxMemory)
			hs.SetTempDir(filepath.Join(tmpDir, "missing_temp_dir"))
			return hs
		}

		cfg := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To:   config.ToConfig{File: filepath.Join(tmpDir, "out_fail.json")},
		}
		err := Run(cfg, Options{MaxMemory: 100})
		if err == nil || !strings.Contains(err.Error(), "spill to disk failed") {
			t.Errorf("expected spill to disk error, got: %v", err)
		}
	})

	t.Run("pipeline step error", func(t *testing.T) {
		cfg := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To: config.ToConfig{
				File: filepath.Join(tmpDir, "out.json"),
				Pipeline: []config.StepConfig{
					{Action: "unknown_action"},
				},
			},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "step 'unknown_action'") {
			t.Errorf("expected pipeline stage error, got: %v", err)
		}
	})

	t.Run("unsupported output format", func(t *testing.T) {
		cfg := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To:   config.ToConfig{File: filepath.Join(tmpDir, "out.unknown")},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil {
			t.Error("expected serialization error for extension .unknown")
		}
	})

	t.Run("unable to create the output folder", func(t *testing.T) {
		blockingFile := filepath.Join(tmpDir, "not_a_dir")
		_ = os.WriteFile(blockingFile, []byte("block"), 0o644)

		cfg := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To:   config.ToConfig{File: filepath.Join(blockingFile, "out.json")},
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil {
			t.Error("expected error from MkdirAll when the parent is a file")
		}
	})
}

func TestEngineLimit(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "users.json")
	outFile := filepath.Join(tmpDir, "out.json")

	_ = os.WriteFile(src, []byte(`[{"name": "Charlie"}, {"name": "Alice"}, {"name": "Bob"}]`), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{src}},
		To: config.ToConfig{
			File: outFile,
			Pipeline: []config.StepConfig{
				{Action: "sort", Params: map[string]any{"field": "name", "order": "asc"}},
			},
		},
	}

	if err := Run(cfg, Options{MaxMemory: testDefaultMem, Limit: 2}); err != nil {
		t.Fatalf("engine failed with Limit: %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("output file missing: %v", err)
	}

	res, err := format.Parse(".json", rawOut)
	if err != nil {
		t.Fatalf("invalid output JSON: %v", err)
	}
	if len(res) != 2 || res[0]["name"] != "Alice" || res[1]["name"] != "Bob" {
		t.Errorf("expected first 2 sorted items [Alice, Bob], got: %+v", res)
	}
}

func TestEngineTemplateRendering(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "users.json")
	outFile := filepath.Join(tmpDir, "report.md")

	_ = os.WriteFile(src, []byte(`[{"name": "Alice"}]`), 0o644)

	t.Run("renders config template and allows CLI override", func(t *testing.T) {
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{src}},
			To: config.ToConfig{
				File:     outFile,
				Template: "- Config: {{ .name }}",
			},
		}

		// 1. Rendu avec le template défini dans la config
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true}); err != nil {
			t.Fatalf("template rendering from config failed: %v", err)
		}
		got, err := os.ReadFile(outFile)
		if err != nil || string(got) != "- Config: Alice\n" {
			t.Errorf("unexpected output from config template: err=%v out=%q", err, string(got))
		}

		// 2. Surcharge via Options.ToTemplate (--to-template)
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, ToTemplate: "- CLI: {{ upper .name }}"}); err != nil {
			t.Fatalf("template rendering with CLI override failed: %v", err)
		}
		gotOverride, err := os.ReadFile(outFile)
		if err != nil || string(gotOverride) != "- CLI: ALICE\n" {
			t.Errorf("unexpected output from CLI template override: err=%v out=%q", err, string(gotOverride))
		}
	})

	t.Run("template rendering error propagates", func(t *testing.T) {
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{src}},
			To: config.ToConfig{
				File:     outFile,
				Template: "{{ .unclosed",
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected error when template syntax is invalid")
		}
	})
}

type failingStore struct {
	engineStore
	appendErr  error
	allErr     error
	replaceErr error
}

func (f *failingStore) Append(items []store.Item) error {
	if f.appendErr != nil {
		return f.appendErr
	}
	return f.engineStore.Append(items)
}

func (f *failingStore) All() ([]store.Item, error) {
	if f.allErr != nil {
		return nil, f.allErr
	}
	return f.engineStore.All()
}

func (f *failingStore) Replace(items []store.Item) error {
	if f.replaceErr != nil {
		return f.replaceErr
	}
	return f.engineStore.Replace(items)
}

func TestEngineStoreErrors(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "valid.json")
	_ = os.WriteFile(validSrc, []byte(`[{"id": 1}]`), 0o644)

	cfg := &config.Config{
		From: config.FromConfig{Files: []string{validSrc}},
		To:   config.ToConfig{File: filepath.Join(tmpDir, "out.json")},
	}

	origNewStore := newStore
	t.Cleanup(func() { newStore = origNewStore })

	t.Run("st.Append error", func(t *testing.T) {
		newStore = func(maxMemory uint64) engineStore {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				appendErr:   fmt.Errorf("simulated Append error"),
			}
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "simulated Append error") {
			t.Errorf("expected Append error, got: %v", err)
		}
	})

	t.Run("st.All error", func(t *testing.T) {
		newStore = func(maxMemory uint64) engineStore {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				allErr:      fmt.Errorf("simulated All error"),
			}
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "simulated All error") {
			t.Errorf("expected All error, got: %v", err)
		}
	})

	t.Run("st.Replace error", func(t *testing.T) {
		newStore = func(maxMemory uint64) engineStore {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				replaceErr:  fmt.Errorf("simulated Replace error"),
			}
		}
		err := Run(cfg, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "simulated Replace error") {
			t.Errorf("expected Replace error, got: %v", err)
		}
	})
}
