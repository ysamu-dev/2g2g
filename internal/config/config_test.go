package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
	cfgPath := filepath.Join(t.TempDir(), "config.yaml")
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
	if cfg.To.Aggregate != "append" {
		t.Errorf("aggregate par défaut attendu 'append', obtenu '%s'", cfg.To.Aggregate)
	}
	if cfg.To.File != "custom_out/result.json" {
		t.Errorf("expansion env échouée, obtenu '%s'", cfg.To.File)
	}
}

func TestLoadExplicitValuesAndExistingExternalFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Création de fichiers factices existants pour valider la sémantique
	tplPath := filepath.Join(tmpDir, "report.tmpl")
	aggWasmPath := filepath.Join(tmpDir, "agg.wasm")
	stepWasmPath := filepath.Join(tmpDir, "step.wasm")

	for _, p := range []string{tplPath, aggWasmPath, stepWasmPath} {
		if err := os.WriteFile(p, []byte("dummy"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Utilisation de filepath.ToSlash pour compatibilité Windows dans le YAML
	yamlContent := fmt.Sprintf(`
on_error: "tolerant"
dead_letter_file: "errors.jsonl"
from:
  - "data/*.json"
to:
  file: "out.json"
  template: "%s"
  aggregate: "%s"
  pipeline:
    - action: "%s"
      params:
        mode: "test"
`, filepath.ToSlash(tplPath), filepath.ToSlash(aggWasmPath), filepath.ToSlash(stepWasmPath))

	cfgPath := filepath.Join(tmpDir, "config.yaml")
	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("attendu config valide avec fichiers externes existants, erreur : %v", err)
	}

	if cfg.OnError != "tolerant" {
		t.Errorf("attendu on_error 'tolerant', obtenu '%s'", cfg.OnError)
	}
	if cfg.To.Aggregate != filepath.ToSlash(aggWasmPath) {
		t.Errorf("attendu aggregate '%s', obtenu '%s'", filepath.ToSlash(aggWasmPath), cfg.To.Aggregate)
	}
}

func TestLoadErrors(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("fichier introuvable", func(t *testing.T) {
		_, err := Load(filepath.Join(tmpDir, "inexistant.yaml"))
		if err == nil || !strings.Contains(err.Error(), "lecture impossible") {
			t.Errorf("attendu erreur de lecture, obtenu : %v", err)
		}
	})

	t.Run("syntaxe YAML invalide", func(t *testing.T) {
		badPath := filepath.Join(tmpDir, "bad.yaml")
		if err := os.WriteFile(badPath, []byte("from: [unclosed"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := Load(badPath)
		if err == nil || !strings.Contains(err.Error(), "syntaxe YAML invalide") {
			t.Errorf("attendu erreur de syntaxe YAML, obtenu : %v", err)
		}
	})

	semanticTests := []struct {
		name        string
		yaml        string
		errContains string
	}{
		{
			name: "template introuvable",
			yaml: `
from: ["a.json"]
to:
  file: "out.json"
  template: "/chemin/inexistant/template.tmpl"
`,
			errContains: "fichier template introuvable",
		},
		{
			name: "plugin aggregate introuvable",
			yaml: `
from: ["a.json"]
to:
  file: "out.json"
  aggregate: "/chemin/inexistant/agg.wasm"
`,
			errContains: "plugin d'agrégation introuvable",
		},
		{
			name: "plugin pipeline introuvable",
			yaml: `
from: ["a.json"]
to:
  file: "out.json"
  pipeline:
    - action: "/chemin/inexistant/mask.wasm"
`,
			errContains: "plugin Wasm introuvable",
		},
	}

	for _, tc := range semanticTests {
		t.Run(tc.name, func(t *testing.T) {
			p := filepath.Join(tmpDir, strings.ReplaceAll(tc.name, " ", "_")+".yaml")
			if err := os.WriteFile(p, []byte(tc.yaml), 0o644); err != nil {
				t.Fatal(err)
			}

			_, err := Load(p)
			if err == nil {
				t.Fatalf("attendu une erreur sémantique pour '%s', obtenu nil", tc.name)
			}
			if !strings.Contains(err.Error(), tc.errContains) {
				t.Errorf("attendu erreur contenant %q, obtenu : %v", tc.errContains, err)
			}
		})
	}
}

func TestValidateSchemaErrors(t *testing.T) {
	tests := []struct {
		name string
		yaml string
	}{
		{
			name: "YAML mal formé - crochet non fermé",
			yaml: "from: [a.json\nto:\n  file: out.json\n",
		},
		{
			name: "YAML mal formé - tabulation interdite",
			yaml: "from:\n\t- a.json\nto:\n  file: out.json\n",
		},
		{
			name: "YAML mal formé - indentation incohérente",
			yaml: "from:\n  - a.json\n to:\n  file: out.json\n",
		},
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
				t.Errorf("une erreur était attendue pour le cas '%s'", tc.name)
			}
		})
	}
}

func TestInternalSchemaAndUnmarshalErrors(t *testing.T) {
	validYAML := []byte("from: [a.json]\nto:\n  file: out.json\n")

	// Sauvegarde et restauration automatique du schéma embarqué
	origSchema := schemaBytes
	t.Cleanup(func() { schemaBytes = origSchema })

	t.Run("erreur lecture JSON du schéma", func(t *testing.T) {
		schemaBytes = []byte("{invalid-json")
		err := ValidateSchema(validYAML)
		if err == nil || !strings.Contains(err.Error(), "erreur interne de lecture du schéma") {
			t.Errorf("attendu erreur lecture schéma, obtenu : %v", err)
		}
	})

	t.Run("erreur ajout ressource schéma", func(t *testing.T) {
		schemaBytes = origSchema
		origURL := schemaURL
		t.Cleanup(func() { schemaURL = origURL })

		// Une URL mal formée (ex: caractère de contrôle ou schéma d'URL invalide) fait échouer AddResource
		schemaURL = "http://[::1]:namedport"

		err := ValidateSchema(validYAML)
		if err == nil || !strings.Contains(err.Error(), "erreur ajout ressource schéma") {
			t.Errorf("attendu erreur ajout ressource schéma, obtenu : %v", err)
		}
	})

	t.Run("erreur compilation schéma", func(t *testing.T) {
		// Une référence $ref introuvable fait échouer c.Compile
		schemaBytes = []byte(`{"$ref": "#/definitions/Introuvable"}`)
		err := ValidateSchema(validYAML)
		if err == nil || !strings.Contains(err.Error(), "erreur compilation schéma") {
			t.Errorf("attendu erreur compilation schéma, obtenu : %v", err)
		}
	})

	t.Run("erreur décodage YAML vers struct Config", func(t *testing.T) {
		schemaBytes = origSchema
		cfgPath := filepath.Join(t.TempDir(), "valid.yaml")
		if err := os.WriteFile(cfgPath, validYAML, 0o644); err != nil {
			t.Fatal(err)
		}

		origYAMLUnmarshal := yamlUnmarshal
		t.Cleanup(func() { yamlUnmarshal = origYAMLUnmarshal })

		yamlUnmarshal = func(in []byte, out any) error {
			return fmt.Errorf("erreur simulée unmarshal")
		}

		_, err := Load(cfgPath)
		if err == nil || !strings.Contains(err.Error(), "décodage YAML impossible") {
			t.Errorf("attendu erreur décodage YAML, obtenu : %v", err)
		}
	})
}
