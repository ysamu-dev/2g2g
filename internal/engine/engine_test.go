package engine

import (
	"os"
	"path/filepath"
	"testing"

	"2g2g/internal/config"
	"2g2g/internal/format"
)

func TestEngineEndToEndNTo1(t *testing.T) {
	tmpDir := t.TempDir()

	src1 := filepath.Join(tmpDir, "users_1.json")
	src2 := filepath.Join(tmpDir, "users_2.yaml")
	outFile := filepath.Join(tmpDir, "out", "merged.json")

	_ = os.WriteFile(src1, []byte(`[{"name": "Charlie"}, {"name": "Alice"}]`), 0o644)
	_ = os.WriteFile(src2, []byte("- name: Bob\n"), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    []string{filepath.Join(tmpDir, "users_*")},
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

	if err := Run(cfg, Options{DryRun: false, MaxMemory: 64 * 1024 * 1024}); err != nil {
		t.Fatalf("échec exécution moteur : %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("fichier de sortie non créé : %v", err)
	}

	res, err := format.Parse(".json", rawOut)
	if err != nil {
		t.Fatalf("sortie JSON invalide : %v", err)
	}

	if len(res) != 3 {
		t.Fatalf("3 items attendus, obtenu %d", len(res))
	}
	if res[0]["name"] != "Alice" || res[1]["name"] != "Bob" || res[2]["name"] != "Charlie" {
		t.Errorf("tri incorrect : %+v", res)
	}
}

func TestEngineDryRunDoesNotWriteFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "data.json")
	outFile := filepath.Join(tmpDir, "should_not_exist.json")

	_ = os.WriteFile(src, []byte(`[{"id": 1}]`), 0o644)

	cfg := &config.Config{
		OnError: "strict",
		From:    []string{src},
		To:      config.ToConfig{File: outFile},
	}

	if err := Run(cfg, Options{DryRun: true, MaxMemory: 64 * 1024 * 1024}); err != nil {
		t.Fatalf("échec dry-run : %v", err)
	}

	if _, err := os.Stat(outFile); !os.IsNotExist(err) {
		t.Error("aucun fichier de sortie ne doit être créé en mode --dry-run")
	}
}

func TestEngineOnErrorTolerantVsStrict(t *testing.T) {
	tmpDir := t.TempDir()
	validSrc := filepath.Join(tmpDir, "1_valid.json")
	brokenSrc := filepath.Join(tmpDir, "2_broken.json")
	outFile := filepath.Join(tmpDir, "out.json")

	_ = os.WriteFile(validSrc, []byte(`[{"name": "Alice"}]`), 0o644)
	_ = os.WriteFile(brokenSrc, []byte(`{invalid json`), 0o644)

	baseCfg := config.Config{
		From: []string{validSrc, brokenSrc},
		To:   config.ToConfig{File: outFile},
	}

	// 1. Mode strict : doit échouer
	strictCfg := baseCfg
	strictCfg.OnError = "strict"
	if err := Run(&strictCfg, Options{MaxMemory: 64 * 1024 * 1024}); err == nil {
		t.Error("le mode 'strict' aurait dû échouer sur un fichier JSON invalide")
	}

	// 2. Mode tolerant : doit ignorer le fichier cassé et produire la sortie avec Alice
	tolerantCfg := baseCfg
	tolerantCfg.OnError = "tolerant"
	if err := Run(&tolerantCfg, Options{MaxMemory: 64 * 1024 * 1024}); err != nil {
		t.Fatalf("le mode 'tolerant' n'aurait pas dû échouer : %v", err)
	}

	rawOut, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatalf("fichier de sortie manquant en mode tolerant : %v", err)
	}
	res, _ := format.Parse(".json", rawOut)
	if len(res) != 1 || res[0]["name"] != "Alice" {
		t.Errorf("attendu uniquement Alice, obtenu : %+v", res)
	}
}
