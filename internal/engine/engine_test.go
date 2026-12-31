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

func TestEngineStreamingPipelineAndLimit(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "big.jsonl")
	outFile := filepath.Join(tmpDir, "out.json")

	// 1 200 lignes pour dépasser streamBatchSize (512) et tester le flush par lots + early stop avec Limit
	var sb strings.Builder
	for i := 0; i < 1200; i++ {
		fmt.Fprintf(&sb, `{"id": %d, "active": %t, "price": 10.0}`+"\n", i, i%2 == 0)
	}
	_ = os.WriteFile(src, []byte(sb.String()), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{src}},
		To: config.ToConfig{
			File: outFile,
			Pipeline: []config.StepConfig{
				{Action: "filter", Params: map[string]any{"condition": "active == true"}},
				{Action: "compute", Params: map[string]any{"field": "ttc", "expression": "price * 1.2"}},
			},
		},
	}

	// 1. Exécution complète avec petit budget RAM pour couvrir le spill en streaming
	if err := Run(cfg, Options{MaxMemory: 50 * 1024, Verbose: true}); err != nil {
		t.Fatalf("streaming pipeline failed: %v", err)
	}
	rawOut, _ := os.ReadFile(outFile)
	res, err := format.Parse(".json", rawOut)
	if err != nil || len(res) != 600 {
		t.Fatalf("expected 600 filtered items, got len=%d err=%v", len(res), err)
	}

	// 2. Exécution avec Limit (arrêt anticipé via errLimitReached en plein streaming)
	if err := Run(cfg, Options{MaxMemory: testDefaultMem, Limit: 550}); err != nil {
		t.Fatalf("streaming pipeline with limit failed: %v", err)
	}
	rawLimited, _ := os.ReadFile(outFile)
	resLimited, _ := format.Parse(".json", rawLimited)
	if len(resLimited) != 550 {
		t.Fatalf("expected 550 items with Limit, got %d", len(resLimited))
	}

	// 3. Erreur runtime dans une action streaming (RowFunc)
	errCfg := &config.Config{
		From: config.FromConfig{Files: []string{src}},
		To: config.ToConfig{
			File: outFile,
			Pipeline: []config.StepConfig{
				{Action: "compute", Params: map[string]any{"field": "bad", "expression": "unknown_var.sub"}},
			},
		},
	}
	if err := Run(errCfg, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected runtime error in streaming RowFunc")
	}

	// 4. Erreur dans une action stream de niveau store (sort)
	sortErrCfg := &config.Config{
		From: config.FromConfig{Files: []string{src}},
		To: config.ToConfig{
			File: outFile,
			Pipeline: []config.StepConfig{
				{Action: "sort", Params: map[string]any{"expression": "unknown_var.sub"}},
			},
		},
	}
	if err := Run(sortErrCfg, Options{MaxMemory: testDefaultMem, Verbose: true}); err == nil {
		t.Error("expected runtime error in streaming sort")
	}
}

func TestEngineDirectJSONLAndStoreJSONLStreaming(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "valid.jsonl")
	brokenSrc := filepath.Join(tmpDir, "broken.jsonl")
	subDir := filepath.Join(tmpDir, "sub_dir")
	_ = os.Mkdir(subDir, 0o755)

	var sb strings.Builder
	for i := 0; i < 20; i++ {
		fmt.Fprintf(&sb, `{"id": %d, "active": %t, "price": 10.0}`+"\n", i, i%2 == 0)
	}
	_ = os.WriteFile(validSrc, []byte(sb.String()), 0o644)
	_ = os.WriteFile(brokenSrc, []byte("{bad json\n"), 0o644)

	// 1. Fast-Path direct JSONL (runDirectJSONLStream) avec Verbose + Limit
	outDirect := filepath.Join(tmpDir, "direct_out.jsonl")
	cfgDirect := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{validSrc}},
		To: config.ToConfig{
			File: outDirect,
			Pipeline: []config.StepConfig{
				{Action: "filter", Params: map[string]any{"condition": "active == true"}},
			},
		},
	}
	if err := Run(cfgDirect, Options{MaxMemory: testDefaultMem, Verbose: true, Limit: 3}); err != nil {
		t.Fatalf("direct JSONL streaming failed: %v", err)
	}
	rawDirect, _ := os.ReadFile(outDirect)
	parsedDirect, err := format.Parse(".jsonl", rawDirect)
	if err != nil || len(parsedDirect) != 3 {
		t.Fatalf("expected 3 JSONL items, got len=%d err=%v", len(parsedDirect), err)
	}

	// 2. Mode tolerant sur runDirectJSONLStream (ignore répertoire et fichier cassé)
	cfgTolerant := &config.Config{
		OnError: "tolerant",
		From:    config.FromConfig{Files: []string{subDir, brokenSrc, validSrc}},
		To:      config.ToConfig{File: outDirect},
	}
	if err := Run(cfgTolerant, Options{MaxMemory: testDefaultMem}); err != nil {
		t.Fatalf("tolerant direct JSONL failed: %v", err)
	}

	// 3. Mode strict sur runDirectJSONLStream (erreurs lecture, parsing, RowFunc, CheckFileMemory)
	cfgStrictRead := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{subDir}},
		To:      config.ToConfig{File: outDirect},
	}
	if err := Run(cfgStrictRead, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected strict read error in direct JSONL")
	}

	cfgStrictParse := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{brokenSrc}},
		To:      config.ToConfig{File: outDirect},
	}
	if err := Run(cfgStrictParse, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected strict parse error in direct JSONL")
	}

	cfgRowErr := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{validSrc}},
		To: config.ToConfig{
			File: outDirect,
			Pipeline: []config.StepConfig{
				{Action: "compute", Params: map[string]any{"field": "x", "expression": "missing_var.y"}},
			},
		},
	}
	if err := Run(cfgRowErr, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected RowFunc error in direct JSONL")
	}

	// CheckFileMemory dépassé dans runDirectJSONLStream
	if err := Run(cfgDirect, Options{MaxMemory: 100}); err == nil {
		t.Error("expected CheckFileMemory error in direct JSONL")
	}

	// 4. writeStoreJSONL (quand une étape globale comme 'dedup' précède une sortie .jsonl)
	outStoreJSONL := filepath.Join(tmpDir, "store_out.jsonl")
	cfgStoreJSONL := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{validSrc}},
		To: config.ToConfig{
			File: outStoreJSONL,
			Pipeline: []config.StepConfig{
				{Action: "dedup", Params: map[string]any{"field": "id"}},
			},
		},
	}
	if err := Run(cfgStoreJSONL, Options{MaxMemory: testDefaultMem, Verbose: true, Limit: 4}); err != nil {
		t.Fatalf("writeStoreJSONL failed: %v", err)
	}
	rawStoreJSONL, _ := os.ReadFile(outStoreJSONL)
	parsedStoreJSONL, err := format.Parse(".jsonl", rawStoreJSONL)
	if err != nil || len(parsedStoreJSONL) != 4 {
		t.Fatalf("expected 4 items from writeStoreJSONL, got len=%d err=%v", len(parsedStoreJSONL), err)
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

		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true}); err != nil {
			t.Fatalf("template rendering from config failed: %v", err)
		}
		got, err := os.ReadFile(outFile)
		if err != nil || string(got) != "- Config: Alice\n" {
			t.Errorf("unexpected output from config template: err=%v out=%q", err, string(got))
		}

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

type failingEachStore struct {
	engineStore
	eachErr error
}

func (f *failingEachStore) Each(fn func(store.Item) error) error {
	if f.eachErr != nil {
		return f.eachErr
	}
	return f.engineStore.Each(fn)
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
		cfgWithBatch := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To: config.ToConfig{
				File: filepath.Join(tmpDir, "out.json"),
				Pipeline: []config.StepConfig{
					{Action: "dedup", Params: map[string]any{"field": "id"}},
				},
			},
		}
		newStore = func(maxMemory uint64) engineStore {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				replaceErr:  fmt.Errorf("simulated Replace error"),
			}
		}
		err := Run(cfgWithBatch, Options{MaxMemory: testDefaultMem})
		if err == nil || !strings.Contains(err.Error(), "simulated Replace error") {
			t.Errorf("expected Replace error, got: %v", err)
		}
	})

	t.Run("streaming batch CheckMemory/Append and Each errors", func(t *testing.T) {
		// Un bloc RowFunc après 'dedup' force l'exécution de la boucle RowFunc de runPipeline (callCount == 2)
		cfgWithPostRow := &config.Config{
			From: config.FromConfig{Files: []string{validSrc}},
			To: config.ToConfig{
				File: filepath.Join(tmpDir, "out.json"),
				Pipeline: []config.StepConfig{
					{Action: "dedup", Params: map[string]any{"field": "id"}},
					{Action: "filter", Params: map[string]any{"condition": "id == 1"}},
				},
			},
		}

		callCount := 0
		newStore = func(maxMemory uint64) engineStore {
			callCount++
			if callCount == 2 { // nextStore créé par runPipeline
				return &failingStore{
					engineStore: store.NewMemoryStore(maxMemory),
					appendErr:   fmt.Errorf("simulated stream Append error"),
				}
			}
			return store.NewMemoryStore(maxMemory)
		}
		if err := Run(cfgWithPostRow, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected stream Append error")
		}

		// Erreur Each dans collectFinalItems avec Limit > 0
		newStore = func(maxMemory uint64) engineStore {
			return &failingEachStore{
				engineStore: store.NewMemoryStore(maxMemory),
				eachErr:     fmt.Errorf("simulated Each error"),
			}
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Limit: 1}); err == nil {
			t.Error("expected Each error in collectFinalItems")
		}
	})
}

type failingCheckMemStore struct {
	engineStore
	checkErr error
}

func (f *failingCheckMemStore) CheckMemory(b uint64) error {
	if f.checkErr != nil {
		return f.checkErr
	}
	return f.engineStore.CheckMemory(b)
}

func TestEngineRemainingCoverageBranches(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "valid.json")
	_ = os.WriteFile(validSrc, []byte(`[{"id": 1}, {"id": 2}, {"id": 3}]`), 0o644)

	bigSrc := filepath.Join(tmpDir, "big600.jsonl")
	var sb strings.Builder
	for i := 0; i < 600; i++ {
		fmt.Fprintf(&sb, `{"id": %d}`+"\n", i)
	}
	_ = os.WriteFile(bigSrc, []byte(sb.String()), 0o644)

	origNewStore := newStore
	t.Cleanup(func() { newStore = origNewStore })

	// 1. Erreur CompileRow (paramètres invalides sur une action unitaire streaming)
	cfgBadRowCompile := &config.Config{
		From: config.FromConfig{Files: []string{validSrc}},
		To: config.ToConfig{
			File: filepath.Join(tmpDir, "out.json"),
			Pipeline: []config.StepConfig{
				{Action: "filter", Params: map[string]any{"condition": "invalid &&"}},
			},
		},
	}
	if err := Run(cfgBadRowCompile, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected CompileRow error for invalid filter expression")
	}

	// 2. Erreur CheckMemory dans appendStreamBatch + erreur Append dans la boucle >= 512 items
	//    (à la fois en ingestion fusionnée callCount==1 et en runPipeline après dedup callCount==2)
	cfgStreaming := &config.Config{
		From: config.FromConfig{Files: []string{bigSrc}},
		To: config.ToConfig{
			File: filepath.Join(tmpDir, "out.json"),
			Pipeline: []config.StepConfig{
				{Action: "dedup", Params: map[string]any{"field": "id"}},
				{Action: "filter", Params: map[string]any{"condition": "id >= 0"}},
			},
		},
	}

	callCount := 0
	newStore = func(maxMemory uint64) engineStore {
		callCount++
		if callCount == 2 {
			return &failingCheckMemStore{
				engineStore: store.NewMemoryStore(maxMemory),
				checkErr:    fmt.Errorf("simulated CheckMemory error in stream batch"),
			}
		}
		return store.NewMemoryStore(maxMemory)
	}
	if err := Run(cfgStreaming, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected CheckMemory error in appendStreamBatch")
	}

	callCount = 0
	newStore = func(maxMemory uint64) engineStore {
		callCount++
		if callCount == 2 {
			return &failingStore{
				engineStore: store.NewMemoryStore(maxMemory),
				appendErr:   fmt.Errorf("simulated stream batch >= 512 Append error"),
			}
		}
		return store.NewMemoryStore(maxMemory)
	}
	if err := Run(cfgStreaming, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected Append error when batch reaches streamBatchSize (512)")
	}

	// Erreur CheckMemory / Append directement lors de l'ingestion fusionnée (callCount == 1)
	cfgLeadingStream := &config.Config{
		From: config.FromConfig{Files: []string{bigSrc}},
		To: config.ToConfig{
			File: filepath.Join(tmpDir, "out.json"),
			Pipeline: []config.StepConfig{
				{Action: "filter", Params: map[string]any{"condition": "id >= 0"}},
			},
		},
	}
	newStore = func(maxMemory uint64) engineStore {
		return &failingStore{
			engineStore: store.NewMemoryStore(maxMemory),
			appendErr:   fmt.Errorf("simulated leading stream batch Append error"),
		}
	}
	if err := Run(cfgLeadingStream, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected Append error in ingestFilesIntoStore")
	}
	newStore = origNewStore

	// 3. Branche 3 de runPipeline (action globale classique 'dedup') :
	outDedup := filepath.Join(tmpDir, "out_dedup.json")
	cfgBatchNominal := &config.Config{
		From: config.FromConfig{Files: []string{validSrc}},
		To: config.ToConfig{
			File: outDedup,
			Pipeline: []config.StepConfig{
				{Action: "dedup", Params: map[string]any{"field": "id"}},
			},
		},
	}
	if err := Run(cfgBatchNominal, Options{MaxMemory: testDefaultMem, Verbose: true, Limit: 2}); err != nil {
		t.Fatalf("unexpected error on batch action with Limit: %v", err)
	}

	cfgBatchExecErr := &config.Config{
		From: config.FromConfig{Files: []string{validSrc}},
		To: config.ToConfig{
			File: outDedup,
			Pipeline: []config.StepConfig{
				{Action: "dedup", Params: map[string]any{}},
			},
		},
	}
	if err := Run(cfgBatchExecErr, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected action.Execute error on invalid dedup params")
	}

	newStore = func(maxMemory uint64) engineStore {
		return &failingStore{
			engineStore: store.NewMemoryStore(maxMemory),
			allErr:      fmt.Errorf("simulated st.All error before batch action"),
		}
	}
	if err := Run(cfgBatchNominal, Options{MaxMemory: testDefaultMem}); err == nil {
		t.Error("expected st.All error before batch action")
	}
}
