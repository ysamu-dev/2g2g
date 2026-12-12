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

	// Création de deux fichiers sources (JSON + YAML)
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

	err := Run(cfg, Options{DryRun: false, MaxMemory: 64 * 1024 * 1024})
	if err != nil {
		t.Fatalf("échec exécution moteur : %v", err)
	}

	// Vérification du fichier généré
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
