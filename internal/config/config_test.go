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
		t.Fatalf("expected valid config, error got: %v", err)
	}

	if cfg.OnError != "strict" {
		t.Errorf("on_error by default expected 'strict', got '%s'", cfg.OnError)
	}
	if cfg.To.Aggregate != "append" {
		t.Errorf("aggregate by default expected 'append', got '%s'", cfg.To.Aggregate)
	}
	if cfg.To.File != "custom_out/result.json" {
		t.Errorf("env expansion failed, got '%s'", cfg.To.File)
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
		t.Fatalf("expected valid configuration with existing external files, error: %v", err)
	}

	if cfg.OnError != "tolerant" {
		t.Errorf("expected on_error 'tolerant', got '%s'", cfg.OnError)
	}
	if cfg.To.Aggregate != filepath.ToSlash(aggWasmPath) {
		t.Errorf("expected aggregate '%s', got '%s'", filepath.ToSlash(aggWasmPath), cfg.To.Aggregate)
	}
}

func TestLoadErrors(t *testing.T) {
	tmpDir := t.TempDir()

	t.Run("file not found", func(t *testing.T) {
		_, err := Load(filepath.Join(tmpDir, "not_found.yaml"))
		if err == nil || !strings.Contains(err.Error(), "unable to read") {
			t.Errorf("expected read error, got: %v", err)
		}
	})

	t.Run("invalid YAML syntax", func(t *testing.T) {
		badPath := filepath.Join(tmpDir, "bad.yaml")
		if err := os.WriteFile(badPath, []byte("from: [unclosed"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := Load(badPath)
		if err == nil || !strings.Contains(err.Error(), "invalid YAML syntax") {
			t.Errorf("expected YAML syntax error, got: %v", err)
		}
	})

	semanticTests := []struct {
		name        string
		yaml        string
		errContains string
	}{
		{
			name: "template not found",
			yaml: `
from: ["a.json"]
to:
  file: "out.json"
  template: "/path/not_found/template.tmpl"
`,
			errContains: "template file not found",
		},
		{
			name: "plugin aggregate not found",
			yaml: `
from: ["a.json"]
to:
  file: "out.json"
  aggregate: "/path/not_found/agg.wasm"
`,
			errContains: "aggregation plugin not found",
		},
		{
			name: "plugin pipeline not found",
			yaml: `
from: ["a.json"]
to:
  file: "out.json"
  pipeline:
    - action: "/path/not_found/mask.wasm"
`,
			errContains: "WASM plugin not found",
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
				t.Fatalf("expected a semantic error for '%s', got nil", tc.name)
			}
			if !strings.Contains(err.Error(), tc.errContains) {
				t.Errorf("expected containing error %q, got : %v", tc.errContains, err)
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
			name: "Malformed YAML - unclosed bracket",
			yaml: "from: [a.json\nto:\n  file: out.json\n",
		},
		{
			name: "Malformed YAML - tabulation prohibited",
			yaml: "from:\n\t- a.json\nto:\n  file: out.json\n",
		},
		{
			name: "Malformed YAML - inconsistent indentation",
			yaml: "from:\n  - a.json\n to:\n  file: out.json\n",
		},
		{
			name: "missing from field",
			yaml: "to:\n  file: out.json\n",
		},
		{
			name: "invalid on_error value",
			yaml: "on_error: ignore\nfrom: [a.json]\nto:\n  file: out.json\n",
		},
		{
			name: "sort action with no field parameter",
			yaml: "from: [a.json]\nto:\n  file: out.json\n  pipeline:\n    - action: sort\n      params:\n        order: asc\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateSchema([]byte(tc.yaml)); err == nil {
				t.Errorf("an error was expected for the case '%s'", tc.name)
			}
		})
	}
}

func TestValidateSchemaViolation(t *testing.T) {
	invalidStructureYAML := []byte(`
on_error: "forbidden_value"
from:
  - "data.json"
to:
  file: "out.json"
`)

	err := ValidateSchema(invalidStructureYAML)
	if err == nil || !strings.Contains(err.Error(), "schema validation failed") {
		t.Errorf("expected schema validation error, got: %v", err)
	}
}

func TestInternalSchemaAndUnmarshalErrors(t *testing.T) {
	validYAML := []byte("from: [a.json]\nto:\n  file: out.json\n")

	// Sauvegarde et restauration automatique du schéma embarqué
	origSchema := schemaBytes
	t.Cleanup(func() { schemaBytes = origSchema })

	t.Run("error reading JSON schema", func(t *testing.T) {
		schemaBytes = []byte("{invalid-json")
		err := ValidateSchema(validYAML)
		if err == nil || !strings.Contains(err.Error(), "internal error reading the schema") {
			t.Errorf("expected error reading schema, got: %v", err)
		}
	})

	t.Run("error adding resource to schema", func(t *testing.T) {
		schemaBytes = origSchema
		origURL := schemaURL
		t.Cleanup(func() { schemaURL = origURL })

		// Une URL mal formée (ex: caractère de contrôle ou schéma d'URL invalide) fait échouer AddResource
		schemaURL = "http://[::1]:namedport"

		err := ValidateSchema(validYAML)
		if err == nil || !strings.Contains(err.Error(), "error adding resource to schema") {
			t.Errorf("expected error adding resource to schema, got: %v", err)
		}
	})

	t.Run("schema compilation error", func(t *testing.T) {
		// Une référence $ref introuvable fait échouer c.Compile
		schemaBytes = []byte(`{"$ref": "#/definitions/Not_found"}`)
		err := ValidateSchema(validYAML)
		if err == nil || !strings.Contains(err.Error(), "schema compilation error") {
			t.Errorf("expected schema compilation error, got: %v", err)
		}
	})

	t.Run("error decoding YAML into Config struct", func(t *testing.T) {
		schemaBytes = origSchema
		cfgPath := filepath.Join(t.TempDir(), "valid.yaml")
		if err := os.WriteFile(cfgPath, validYAML, 0o644); err != nil {
			t.Fatal(err)
		}

		origYAMLUnmarshal := yamlUnmarshal
		t.Cleanup(func() { yamlUnmarshal = origYAMLUnmarshal })

		yamlUnmarshal = func(in []byte, out any) error {
			return fmt.Errorf("simulated unmarshal error")
		}

		_, err := Load(cfgPath)
		if err == nil || !strings.Contains(err.Error(), "YAML decoding impossible") {
			t.Errorf("expected YAML decoding error, got : %v", err)
		}
	})
}
