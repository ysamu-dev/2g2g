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

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("failed to create parent dir for %s: %v", p, err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("failed to write test file %s: %v", p, err)
	}
	return p
}

func generateJSONL(count int) string {
	var sb strings.Builder
	for i := 0; i < count; i++ {
		fmt.Fprintf(&sb, `{"id": %d, "active": %t, "price": 10.0}`+"\n", i, i%2 == 0)
	}
	return sb.String()
}

func withCustomStore(t *testing.T, factory func(uint64) engineStore) {
	t.Helper()
	orig := newStore
	newStore = factory
	t.Cleanup(func() { newStore = orig })
}

type mockFailingStore struct {
	engineStore
	checkErr   error
	appendErr  error
	allErr     error
	replaceErr error
	eachErr    error
}

func (m *mockFailingStore) CheckMemory(b uint64) error {
	if m.checkErr != nil {
		return m.checkErr
	}
	return m.engineStore.CheckMemory(b)
}

func (m *mockFailingStore) Append(items []store.Item) error {
	if m.appendErr != nil {
		return m.appendErr
	}
	return m.engineStore.Append(items)
}

func (m *mockFailingStore) All() ([]store.Item, error) {
	if m.allErr != nil {
		return nil, m.allErr
	}
	return m.engineStore.All()
}

func (m *mockFailingStore) Replace(items []store.Item) error {
	if m.replaceErr != nil {
		return m.replaceErr
	}
	return m.engineStore.Replace(items)
}

func (m *mockFailingStore) Each(fn func(store.Item) error) error {
	if m.eachErr != nil {
		return m.eachErr
	}
	return m.engineStore.Each(fn)
}

func TestEngine_EndToEndMergeAndSort(t *testing.T) {
	tmpDir := t.TempDir()
	writeTestFile(t, tmpDir, "users_1.json", `[{"name": "Charlie"}, {"name": "Alice"}]`)
	writeTestFile(t, tmpDir, "users_2.yaml", "- name: Bob\n")
	outFile := filepath.Join(tmpDir, "out", "merged.json")

	cfg := &config.Config{
		OnError: "strict",
		From:    config.FromConfig{Files: []string{filepath.Join(tmpDir, "users_*")}},
		To: config.ToConfig{
			File:      outFile,
			Aggregate: "append",
			Pipeline: []config.StepConfig{
				{Action: "sort", Params: map[string]any{"field": "name", "order": "asc"}},
			},
		},
	}

	if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true}); err != nil {
		t.Fatalf("engine execution failed: %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("output file missing: %v", err)
	}
	res, err := format.Parse(".json", rawOut)
	if err != nil || len(res) != 3 {
		t.Fatalf("expected 3 items, got len=%d err=%v", len(res), err)
	}
	if res[0]["name"] != "Alice" || res[1]["name"] != "Bob" || res[2]["name"] != "Charlie" {
		t.Errorf("unexpected sort order: %+v", res)
	}
}

func TestEngine_DirectOutputStream(t *testing.T) {
	tmpDir := t.TempDir()
	validJSONL := writeTestFile(t, tmpDir, "valid.jsonl", generateJSONL(20))
	exactTwoJSONL := writeTestFile(t, tmpDir, "exact_two.jsonl", generateJSONL(2))
	secondJSONL := writeTestFile(t, tmpDir, "second.jsonl", generateJSONL(5))
	validYAML := writeTestFile(t, tmpDir, "valid.yaml", "- id: 100\n  active: true\n")
	brokenJSONL := writeTestFile(t, tmpDir, "broken.jsonl", "{bad json\n")
	readOnlyOut := writeTestFile(t, tmpDir, "readonly.jsonl", "")
	_ = os.Chmod(readOnlyOut, 0o400)
	subDir := filepath.Join(tmpDir, "sub_dir")
	_ = os.Mkdir(subDir, 0o755)

	t.Run("streams JSONL directly with fused filter and Limit", func(t *testing.T) {
		outFile := filepath.Join(tmpDir, "nested", "direct.jsonl")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{validJSONL, secondJSONL}},
			To: config.ToConfig{
				File: outFile,
				Pipeline: []config.StepConfig{
					{Action: "filter", Params: map[string]any{"condition": "active == true"}},
				},
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true, Limit: 3}); err != nil {
			t.Fatalf("direct stream failed: %v", err)
		}
		raw, _ := os.ReadFile(outFile)
		parsed, err := format.Parse(".jsonl", raw)
		if err != nil || len(parsed) != 3 {
			t.Fatalf("expected 3 items, got len=%d err=%v", len(parsed), err)
		}
	})

	t.Run("stops early across multiple files when Limit is reached at exact boundary of first file", func(t *testing.T) {
		outFile := filepath.Join(tmpDir, "multi_limit.jsonl")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{exactTwoJSONL, secondJSONL}},
			To:      config.ToConfig{File: outFile},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Limit: 2}); err != nil {
			t.Fatalf("multi-file limit failed: %v", err)
		}
	})

	t.Run("streams JSONL input directly into JSON array output", func(t *testing.T) {
		outFile := filepath.Join(tmpDir, "direct.json")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{validJSONL}},
			To:      config.ToConfig{File: outFile},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err != nil {
			t.Fatalf("direct JSON output failed: %v", err)
		}
		raw, _ := os.ReadFile(outFile)
		parsed, err := format.Parse(".json", raw)
		if err != nil || len(parsed) != 20 {
			t.Fatalf("expected 20 items, got len=%d err=%v", len(parsed), err)
		}
	})

	t.Run("short-circuits consecutive filters when first filter rejects row", func(t *testing.T) {
		outFile := filepath.Join(tmpDir, "empty_filtered.jsonl")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{validJSONL}},
			To: config.ToConfig{
				File: outFile,
				Pipeline: []config.StepConfig{
					{Action: "filter", Params: map[string]any{"condition": "id == 9999"}},
					{Action: "filter", Params: map[string]any{"condition": "price > 0"}},
				},
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err != nil {
			t.Fatalf("consecutive filter failed: %v", err)
		}
	})

	t.Run("skips unreadable and broken files in tolerant mode", func(t *testing.T) {
		outFile := filepath.Join(tmpDir, "tolerant.jsonl")
		cfg := &config.Config{
			OnError: "tolerant",
			From:    config.FromConfig{Files: []string{subDir, brokenJSONL, validJSONL}},
			To:      config.ToConfig{File: outFile},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err != nil {
			t.Fatalf("tolerant mode failed: %v", err)
		}
	})

	t.Run("propagates read, parse, expression, encoding, memory and file creation errors", func(t *testing.T) {
		outFile := filepath.Join(tmpDir, "err.jsonl")

		cases := []struct {
			name string
			cfg  *config.Config
			opts Options
		}{
			{
				name: "unreadable directory in strict mode",
				cfg:  &config.Config{OnError: "strict", From: config.FromConfig{Files: []string{subDir}}, To: config.ToConfig{File: outFile}},
				opts: Options{MaxMemory: testDefaultMem},
			},
			{
				name: "invalid JSONL in strict mode",
				cfg:  &config.Config{OnError: "strict", From: config.FromConfig{Files: []string{brokenJSONL}}, To: config.ToConfig{File: outFile}},
				opts: Options{MaxMemory: testDefaultMem},
			},
			{
				name: "runtime expression error in RowFunc",
				cfg: &config.Config{
					OnError: "strict",
					From:    config.FromConfig{Files: []string{validJSONL}},
					To: config.ToConfig{
						File:     outFile,
						Pipeline: []config.StepConfig{{Action: "compute", Params: map[string]any{"field": "x", "expression": "missing.y"}}},
					},
				},
				opts: Options{MaxMemory: testDefaultMem},
			},
			{
				name: "JSON encoding error on NaN value",
				cfg: &config.Config{
					OnError: "strict",
					From:    config.FromConfig{Files: []string{validJSONL}},
					To: config.ToConfig{
						File:     outFile,
						Pipeline: []config.StepConfig{{Action: "compute", Params: map[string]any{"field": "nan", "expression": "0.0 / 0.0"}}},
					},
				},
				opts: Options{MaxMemory: testDefaultMem},
			},
			{
				name: "non-streamable YAML exceeds memory threshold",
				cfg:  &config.Config{OnError: "strict", From: config.FromConfig{Files: []string{validYAML}}, To: config.ToConfig{File: outFile}},
				opts: Options{MaxMemory: 100},
			},
			{
				name: "target file is read-only",
				cfg:  &config.Config{From: config.FromConfig{Files: []string{validJSONL}}, To: config.ToConfig{File: readOnlyOut}},
				opts: Options{MaxMemory: testDefaultMem},
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if err := Run(tc.cfg, tc.opts); err == nil {
					t.Errorf("expected error for case %q", tc.name)
				}
			})
		}

		blockingFile := writeTestFile(t, tmpDir, "blocking_file", "x")
		cfgBadDir := &config.Config{
			From: config.FromConfig{Files: []string{validJSONL}},
			To:   config.ToConfig{File: filepath.Join(blockingFile, "out.jsonl")},
		}
		if err := Run(cfgBadDir, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected MkdirAll error when parent path is a file")
		}
	})
}

func TestEngine_FusedIngestionIntoStore(t *testing.T) {
	tmpDir := t.TempDir()
	bigJSONL := writeTestFile(t, tmpDir, "big1200.jsonl", generateJSONL(1200))
	smallJSONL1 := writeTestFile(t, tmpDir, "small1.jsonl", generateJSONL(2))
	smallJSONL2 := writeTestFile(t, tmpDir, "small2.jsonl", generateJSONL(2))
	yaml1 := writeTestFile(t, tmpDir, "a.yaml", "- id: 1\n- id: 2\n- id: 3\n")
	yaml2 := writeTestFile(t, tmpDir, "b.yaml", "- id: 4\n")
	outXML := filepath.Join(tmpDir, "out.xml")

	t.Run("spills to disk cleanly when memory budget is tight", func(t *testing.T) {
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{bigJSONL}},
			To: config.ToConfig{
				File: outXML,
				Pipeline: []config.StepConfig{
					{Action: "filter", Params: map[string]any{"condition": "active == true"}},
					{Action: "compute", Params: map[string]any{"field": "ttc", "expression": "price * 1.2"}},
				},
			},
		}
		if err := Run(cfg, Options{MaxMemory: 50 * 1024, Verbose: true}); err != nil {
			t.Fatalf("fused ingestion with disk spill failed: %v", err)
		}
		raw, _ := os.ReadFile(outXML)
		res, err := format.Parse(".xml", raw)
		if err != nil || len(res) != 600 {
			t.Fatalf("expected 600 items, got len=%d err=%v", len(res), err)
		}
	})

	t.Run("stops ingestion early when Limit is reached (mid-batch and exact batch boundary)", func(t *testing.T) {
		cfgFused := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{bigJSONL}},
			To: config.ToConfig{
				File:     outXML,
				Pipeline: []config.StepConfig{{Action: "filter", Params: map[string]any{"condition": "id >= 0"}}},
			},
		}
		if err := Run(cfgFused, Options{MaxMemory: testDefaultMem, Limit: 550}); err != nil {
			t.Fatalf("limit 550 failed: %v", err)
		}
		if err := Run(cfgFused, Options{MaxMemory: testDefaultMem, Limit: 512}); err != nil {
			t.Fatalf("limit 512 failed: %v", err)
		}

		cfgMultiStream := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{smallJSONL1, smallJSONL2}},
			To:      config.ToConfig{File: outXML},
		}
		if err := Run(cfgMultiStream, Options{MaxMemory: testDefaultMem, Limit: 2}); err != nil {
			t.Fatalf("multi-file stream limit failed: %v", err)
		}

		cfgMultiYAML := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{yaml1, yaml2}},
			To:      config.ToConfig{File: outXML},
		}
		if err := Run(cfgMultiYAML, Options{MaxMemory: testDefaultMem, Limit: 2}); err != nil {
			t.Fatalf("multi-file YAML limit failed: %v", err)
		}
	})

	t.Run("handles stream parse errors and RowFunc errors during ingestion", func(t *testing.T) {
		missingJSONL := filepath.Join(tmpDir, "missing.jsonl")
		if err := readInputItemsStream(missingJSONL, "", func(store.Item) error { return nil }); err == nil {
			t.Error("expected open error for missing JSONL file")
		}

		brokenYAML := writeTestFile(t, tmpDir, "broken.yaml", ":\n  - [unclosed")
		if err := readInputItemsStream(brokenYAML, "", func(store.Item) error { return nil }); err == nil {
			t.Error("expected parse error for malformed YAML file")
		}

		cfgRowErr := &config.Config{
			From: config.FromConfig{Files: []string{bigJSONL}},
			To: config.ToConfig{
				File:     outXML,
				Pipeline: []config.StepConfig{{Action: "compute", Params: map[string]any{"field": "bad", "expression": "unknown.sub"}}},
			},
		}
		if err := Run(cfgRowErr, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected RowFunc runtime error during ingestion")
		}
	})
}

func TestEngine_PostGlobalPipelineAndStoreStreamOutput(t *testing.T) {
	tmpDir := t.TempDir()
	bigJSONL := writeTestFile(t, tmpDir, "big600.jsonl", generateJSONL(600))
	smallJSONL := writeTestFile(t, tmpDir, "small.jsonl", generateJSONL(5))
	yaml3 := writeTestFile(t, tmpDir, "three.yaml", "- id: 1\n- id: 2\n- id: 3\n")
	outXML := filepath.Join(tmpDir, "post_global.xml")
	outJSONL := filepath.Join(tmpDir, "post_global.jsonl")

	t.Run("executes fused RowFunc stage after global dedup with batching and Limit", func(t *testing.T) {
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{bigJSONL}},
			To: config.ToConfig{
				File: outXML,
				Pipeline: []config.StepConfig{
					{Action: "dedup", Params: map[string]any{"field": "id"}},
					{Action: "filter", Params: map[string]any{"condition": "id >= 0"}},
				},
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true, Limit: 550}); err != nil {
			t.Fatalf("post-global fused pipeline failed: %v", err)
		}
	})

	t.Run("flushes partial trailing batch after global step", func(t *testing.T) {
		outPartial := filepath.Join(tmpDir, "partial_post.xml")
		cfgPartial := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{yaml3}},
			To: config.ToConfig{
				File: outPartial,
				Pipeline: []config.StepConfig{
					{Action: "dedup", Params: map[string]any{"field": "id"}},
					{Action: "filter", Params: map[string]any{"condition": "id >= 1"}},
				},
			},
		}
		if err := Run(cfgPartial, Options{MaxMemory: testDefaultMem}); err != nil {
			t.Fatalf("partial post-global batch failed: %v", err)
		}

		calls := 0
		withCustomStore(t, func(m uint64) engineStore {
			calls++
			if calls == 2 {
				return &mockFailingStore{engineStore: store.NewMemoryStore(m), appendErr: fmt.Errorf("trailing flush fail")}
			}
			return store.NewMemoryStore(m)
		})
		if err := Run(cfgPartial, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected trailing batch Append error in post-global pipeline")
		}
	})

	t.Run("streams store items to JSONL output with Limit", func(t *testing.T) {
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{bigJSONL}},
			To: config.ToConfig{
				File:     outJSONL,
				Pipeline: []config.StepConfig{{Action: "dedup", Params: map[string]any{"field": "id"}}},
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true, Limit: 5}); err != nil {
			t.Fatalf("writeStoreStream failed: %v", err)
		}
		raw, _ := os.ReadFile(outJSONL)
		parsed, err := format.Parse(".jsonl", raw)
		if err != nil || len(parsed) != 5 {
			t.Fatalf("expected 5 JSONL items, got len=%d err=%v", len(parsed), err)
		}
	})

	t.Run("propagates errors in post-global stages and writeStoreStream", func(t *testing.T) {
		readOnlyJSONL := writeTestFile(t, tmpDir, "readonly_post.jsonl", "")
		_ = os.Chmod(readOnlyJSONL, 0o400)
		blockingFile := writeTestFile(t, tmpDir, "blocking", "x")

		errorConfigs := []*config.Config{
			{ // Invalid RowFunc expression after dedup
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File: outXML,
					Pipeline: []config.StepConfig{
						{Action: "dedup", Params: map[string]any{"field": "id"}},
						{Action: "filter", Params: map[string]any{"condition": "invalid &&"}},
					},
				},
			},
			{ // Runtime error in RowFunc after dedup
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File: outXML,
					Pipeline: []config.StepConfig{
						{Action: "dedup", Params: map[string]any{"field": "id"}},
						{Action: "compute", Params: map[string]any{"field": "x", "expression": "missing.y"}},
					},
				},
			},
			{ // Stream action (sort) runtime error
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File:     outXML,
					Pipeline: []config.StepConfig{{Action: "sort", Params: map[string]any{"expression": "missing.y"}}},
				},
			},
			{ // Classic batch action (dedup) invalid params
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File:     outXML,
					Pipeline: []config.StepConfig{{Action: "dedup", Params: map[string]any{}}},
				},
			},
			{ // writeStoreStream MkdirAll error
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File:     filepath.Join(blockingFile, "out.jsonl"),
					Pipeline: []config.StepConfig{{Action: "dedup", Params: map[string]any{"field": "id"}}},
				},
			},
			{ // writeStoreStream OpenFile error (target is read-only)
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File:     readOnlyJSONL,
					Pipeline: []config.StepConfig{{Action: "dedup", Params: map[string]any{"field": "id"}}},
				},
			},
			{ // writeStoreStream JSON encoding error on NaN
				From: config.FromConfig{Files: []string{smallJSONL}},
				To: config.ToConfig{
					File: outJSONL,
					Pipeline: []config.StepConfig{
						{Action: "dedup", Params: map[string]any{"field": "id"}},
						{Action: "compute", Params: map[string]any{"field": "nan", "expression": "0.0 / 0.0"}},
					},
				},
			},
		}

		for idx, cfg := range errorConfigs {
			if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true}); err == nil {
				t.Errorf("expected error for post-global case #%d", idx)
			}
		}
	})
}

func TestEngine_FormatsTemplatesDryRunAndLimits(t *testing.T) {
	tmpDir := t.TempDir()
	srcJSON := writeTestFile(t, tmpDir, "users.json", `[{"name": "Charlie"}, {"name": "Alice"}, {"name": "Bob"}]`)
	srcCSV := writeTestFile(t, tmpDir, "in.csv", "name;city\nAlice;Paris\n")
	outCSV := filepath.Join(tmpDir, "out.csv")

	t.Run("converts custom CSV delimiters", func(t *testing.T) {
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{srcCSV}, Delimiter: ";"},
			To:      config.ToConfig{File: outCSV, Delimiter: "|"},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err != nil {
			t.Fatalf("CSV delimiter conversion failed: %v", err)
		}
		got, _ := os.ReadFile(outCSV)
		if string(got) != "city|name\nParis|Alice\n" {
			t.Errorf("unexpected CSV output: %q", string(got))
		}
	})

	t.Run("dry-run prints output without writing file", func(t *testing.T) {
		ghostFile := filepath.Join(tmpDir, "should_not_exist.json")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{srcJSON}},
			To:      config.ToConfig{File: ghostFile},
		}
		if err := Run(cfg, Options{DryRun: true, MaxMemory: testDefaultMem, Verbose: true}); err != nil {
			t.Fatalf("dry-run failed: %v", err)
		}
		if _, err := os.Stat(ghostFile); !os.IsNotExist(err) {
			t.Error("no file should be created in dry-run mode")
		}
	})

	t.Run("applies Limit after global sort", func(t *testing.T) {
		outXML := filepath.Join(tmpDir, "sorted_limited.xml")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{srcJSON}},
			To: config.ToConfig{
				File:     outXML,
				Pipeline: []config.StepConfig{{Action: "sort", Params: map[string]any{"field": "name", "order": "asc"}}},
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Limit: 2}); err != nil {
			t.Fatalf("sorted limit failed: %v", err)
		}
		raw, _ := os.ReadFile(outXML)
		res, _ := format.Parse(".xml", raw)
		if len(res) != 2 || res[0]["name"] != "Alice" || res[1]["name"] != "Bob" {
			t.Errorf("expected [Alice, Bob], got: %+v", res)
		}
	})

	t.Run("renders config template and CLI template override", func(t *testing.T) {
		singleJSON := writeTestFile(t, tmpDir, "single.json", `[{"name": "Alice"}]`)
		outMD := filepath.Join(tmpDir, "report.md")

		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{singleJSON}},
			To:      config.ToConfig{File: outMD, Template: "- Config: {{ .name }}"},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Verbose: true}); err != nil {
			t.Fatalf("config template failed: %v", err)
		}
		if got, _ := os.ReadFile(outMD); string(got) != "- Config: Alice\n" {
			t.Errorf("unexpected template output: %q", string(got))
		}

		if err := Run(cfg, Options{MaxMemory: testDefaultMem, ToTemplate: "- CLI: {{ upper .name }}"}); err != nil {
			t.Fatalf("CLI template override failed: %v", err)
		}
		if got, _ := os.ReadFile(outMD); string(got) != "- CLI: ALICE\n" {
			t.Errorf("unexpected CLI template output: %q", string(got))
		}

		badCfg := &config.Config{
			From: config.FromConfig{Files: []string{singleJSON}},
			To:   config.ToConfig{File: outMD, Template: "{{ .unclosed"},
		}
		if err := Run(badCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected template syntax error")
		}
	})

	t.Run("truncates items in collectFinalItems after classic batch step", func(t *testing.T) {
		outXML := filepath.Join(tmpDir, "dedup_limited.xml")
		cfg := &config.Config{
			OnError: "strict",
			From:    config.FromConfig{Files: []string{srcJSON}},
			To: config.ToConfig{
				File:     outXML,
				Pipeline: []config.StepConfig{{Action: "dedup", Params: map[string]any{"field": "name"}}},
			},
		}
		if err := Run(cfg, Options{MaxMemory: testDefaultMem, Limit: 2}); err != nil {
			t.Fatalf("dedup with Limit failed: %v", err)
		}
	})
}

func TestEngine_ConfigAndStoreFailures(t *testing.T) {
	tmpDir := t.TempDir()
	validYAML := writeTestFile(t, tmpDir, "valid.yaml", "- id: 1\n")
	brokenJSON := writeTestFile(t, tmpDir, "broken.json", "{invalid")
	bigJSONL := writeTestFile(t, tmpDir, "big600.jsonl", generateJSONL(600))
	subDir := filepath.Join(tmpDir, "sub")
	_ = os.Mkdir(subDir, 0o755)
	outXML := filepath.Join(tmpDir, "out.xml")

	t.Run("tolerant vs strict mode on non-streamable inputs", func(t *testing.T) {
		tolerantCfg := &config.Config{
			OnError: "tolerant",
			From:    config.FromConfig{Files: []string{validYAML, subDir, brokenJSON}},
			To:      config.ToConfig{File: outXML},
		}
		if err := Run(tolerantCfg, Options{MaxMemory: testDefaultMem}); err != nil {
			t.Fatalf("tolerant mode failed: %v", err)
		}

		strictRead := &config.Config{OnError: "strict", From: config.FromConfig{Files: []string{subDir}}, To: config.ToConfig{File: outXML}}
		if err := Run(strictRead, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected strict read error")
		}

		strictParse := &config.Config{OnError: "strict", From: config.FromConfig{Files: []string{brokenJSON}}, To: config.ToConfig{File: outXML}}
		if err := Run(strictParse, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected strict parse error")
		}
	})

	t.Run("invalid glob, compile error, unknown action, unsupported format and output dir errors", func(t *testing.T) {
		blockingFile := writeTestFile(t, tmpDir, "block", "x")

		badConfigs := []*config.Config{
			{From: config.FromConfig{Files: []string{"[unclosed-glob"}}, To: config.ToConfig{File: outXML}},
			{From: config.FromConfig{Files: []string{validYAML}}, To: config.ToConfig{File: outXML, Pipeline: []config.StepConfig{{Action: "filter", Params: map[string]any{"condition": "bad &&"}}}}},
			{From: config.FromConfig{Files: []string{validYAML}}, To: config.ToConfig{File: outXML, Pipeline: []config.StepConfig{{Action: "unknown_action"}}}},
			{From: config.FromConfig{Files: []string{validYAML}}, To: config.ToConfig{File: filepath.Join(tmpDir, "out.unknown")}},
			{From: config.FromConfig{Files: []string{validYAML}}, To: config.ToConfig{File: filepath.Join(blockingFile, "out.xml")}},
		}

		for idx, cfg := range badConfigs {
			if err := Run(cfg, Options{MaxMemory: testDefaultMem}); err == nil {
				t.Errorf("expected config/execution error for case #%d", idx)
			}
		}
	})

	t.Run("propagates HybridStore and Store interface failures", func(t *testing.T) {
		baseCfg := &config.Config{
			From: config.FromConfig{Files: []string{validYAML}},
			To:   config.ToConfig{File: outXML},
		}

		// 1. Spill to disk failure
		withCustomStore(t, func(maxMem uint64) engineStore {
			hs := store.NewHybridStore(maxMem)
			hs.SetTempDir(filepath.Join(tmpDir, "non_existent_temp"))
			return hs
		})
		if err := Run(baseCfg, Options{MaxMemory: 100}); err == nil {
			t.Error("expected disk spill error")
		}

		// 2. Append, All, Replace, Each errors on primary store
		withCustomStore(t, func(m uint64) engineStore {
			return &mockFailingStore{engineStore: store.NewMemoryStore(m), appendErr: fmt.Errorf("append fail")}
		})
		if err := Run(baseCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected Append error")
		}

		withCustomStore(t, func(m uint64) engineStore {
			return &mockFailingStore{engineStore: store.NewMemoryStore(m), allErr: fmt.Errorf("all fail")}
		})
		if err := Run(baseCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected All error")
		}

		withCustomStore(t, func(m uint64) engineStore {
			return &mockFailingStore{engineStore: store.NewMemoryStore(m), eachErr: fmt.Errorf("each fail")}
		})
		if err := Run(baseCfg, Options{MaxMemory: testDefaultMem, Limit: 1}); err == nil {
			t.Error("expected Each error in collectFinalItems")
		}

		dedupCfg := &config.Config{
			From: config.FromConfig{Files: []string{validYAML}},
			To:   config.ToConfig{File: outXML, Pipeline: []config.StepConfig{{Action: "dedup", Params: map[string]any{"field": "id"}}}},
		}
		withCustomStore(t, func(m uint64) engineStore {
			return &mockFailingStore{engineStore: store.NewMemoryStore(m), replaceErr: fmt.Errorf("replace fail")}
		})
		if err := Run(dedupCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected Replace error")
		}

		withCustomStore(t, func(m uint64) engineStore {
			return &mockFailingStore{engineStore: store.NewMemoryStore(m), allErr: fmt.Errorf("all before dedup fail")}
		})
		if err := Run(dedupCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected All error before batch action")
		}

		// 3. Batch flush errors in fused ingestion (call #1) and post-global pipeline (call #2)
		leadingBatchCfg := &config.Config{
			From: config.FromConfig{Files: []string{bigJSONL}},
			To:   config.ToConfig{File: outXML, Pipeline: []config.StepConfig{{Action: "filter", Params: map[string]any{"condition": "id >= 0"}}}},
		}
		withCustomStore(t, func(m uint64) engineStore {
			return &mockFailingStore{engineStore: store.NewMemoryStore(m), appendErr: fmt.Errorf("leading batch append fail")}
		})
		if err := Run(leadingBatchCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected leading batch Append error")
		}

		postGlobalBatchCfg := &config.Config{
			From: config.FromConfig{Files: []string{bigJSONL}},
			To: config.ToConfig{
				File: outXML,
				Pipeline: []config.StepConfig{
					{Action: "dedup", Params: map[string]any{"field": "id"}},
					{Action: "filter", Params: map[string]any{"condition": "id >= 0"}},
				},
			},
		}

		calls := 0
		withCustomStore(t, func(m uint64) engineStore {
			calls++
			if calls == 2 {
				return &mockFailingStore{engineStore: store.NewMemoryStore(m), checkErr: fmt.Errorf("check mem fail")}
			}
			return store.NewMemoryStore(m)
		})
		if err := Run(postGlobalBatchCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected CheckMemory error in post-global batch")
		}

		calls = 0
		withCustomStore(t, func(m uint64) engineStore {
			calls++
			if calls == 2 {
				return &mockFailingStore{engineStore: store.NewMemoryStore(m), appendErr: fmt.Errorf("post-global batch append fail")}
			}
			return store.NewMemoryStore(m)
		})
		if err := Run(postGlobalBatchCfg, Options{MaxMemory: testDefaultMem}); err == nil {
			t.Error("expected Append error in post-global batch")
		}
	})
}

func TestRun_CustomFormatsRegistration(t *testing.T) {
	tmpDir := t.TempDir()

	srcFile := filepath.Join(tmpDir, "data.parquet")
	if err := os.WriteFile(srcFile, []byte("dummy"), 0o600); err != nil {
		t.Fatal(err)
	}

	fakeWasm := filepath.Join(tmpDir, "parquet.wasm")
	if err := os.WriteFile(fakeWasm, []byte("not-a-valid-wasm"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		Formats: []map[string]string{
			{".parquet": fakeWasm},
		},
		From: config.FromConfig{Files: []string{srcFile}},
		To: config.ToConfig{
			File: filepath.Join(tmpDir, "out.json"),
		},
	}

	// Verbose: true active le fmt.Fprintf ; le faux .wasm déclenche ensuite le defer format.Unregister
	err := Run(cfg, Options{Verbose: true})
	if err == nil {
		t.Fatal("expected error with invalid wasm binary, got nil")
	}

	// Vérifie que le defer format.Unregister a bien nettoyé le registre global
	if format.IsSupported(".parquet") {
		t.Fatal("expected .parquet to be unregistered after Run")
	}
}
