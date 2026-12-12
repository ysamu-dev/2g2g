package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadValidConfigAndEnv(t *testing.T) {
	t.Setenv("TEST_OUT_DIR", "custom_out")

	yamlContent := `
from:
  - "data/*.json"
to:
  file: "${TEST_OUT_DIR}/result.json"
  pipeline:
    - action: sort
      params:
        field: "name"
        order: "desc"
`
	cfgPath := filepath.Join(t.TempDir(), "pipeline.yaml")
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("attendu config valide, erreur obtenue : %v", err)
	}

	if cfg.OnError != "strict" {
		t.Errorf("on_error par défaut attendu 'strict', obtenu '%s'", cfg.OnError)
	}
	if cfg.To.File != "custom_out/result.json" {
		t.Errorf("expansion env échouée, obtenu '%s'", cfg.To.File)
	}
}

func TestValidateSchemaErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "champ from manquant",
			yaml: "to:\n  file: out.json\n",
		},
		{
			name: "valeur on_error invalide",
			yaml: "on_error: ignore\nfrom: [a.json]\nto:\n  file: out.json\n",
		},
		{
			name: "action sort sans paramètre field",
			yaml: "from: [a.json]\nto:\n  file: out.json\n  pipeline:\n    - action: sort\n      params:\n        order: asc\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateSchema([]byte(tc.yaml)); err == nil {
				t.Errorf("une erreur de schéma était attendue pour le cas '%s'", tc.name)
			}
		})
	}
}
