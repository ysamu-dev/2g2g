package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadValidConfigAndEnv(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("TEST_OUT_DIR", "custom_out")

	// Création d'un fichier source réel correspondant au glob
	srcPath := filepath.Join(tmpDir, "users.json")
	if err := os.WriteFile(srcPath, []byte(`[{"name": "Alice"}]`), 0o644); err != nil {
		t.Fatal(err)
	}

	yamlContent := fmt.Sprintf(`
from:
  - "%s/*.json"
to:
  file: "${TEST_OUT_DIR}/result.json"
  template: '{"user": {{ toJson .name }}}'
  pipeline:
    - action: sort
      params:
        field: "name"
        order: "desc"
`, filepath.ToSlash(tmpDir))

	cfgPath := filepath.Join(tmpDir, "config.yaml")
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
	if cfg.To.Template != `{"user": {{ toJson .name }}}` {
		t.Errorf("unexpected inline template: %q", cfg.To.Template)
	}
}

func TestLoadExplicitValuesAndExistingExternalFiles(t *testing.T) {
	tmpDir := t.TempDir()

	// Création des fichiers factices existants pour valider la sémantique
	srcPath := filepath.Join(tmpDir, "input.csv")
	tplPath := filepath.Join(tmpDir, "report.tmpl")
	aggWasmPath := filepath.Join(tmpDir, "agg.wasm")
	stepWasmPath := filepath.Join(tmpDir, "step.wasm")

	for _, p := range []string{srcPath, tplPath, aggWasmPath, stepWasmPath} {
		if err := os.WriteFile(p, []byte("dummy"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Utilisation de la syntaxe objet pour 'from' avec delimiter et filepath.ToSlash pour Windows
	yamlContent := fmt.Sprintf(`
on_error: "tolerant"
dead_letter_file: "errors.jsonl"
from:
  files:
    - "%s"
  delimiter: ";"
to:
  file: "out.csv"
  delimiter: "|"
  template: "%s"
  aggregate: "%s"
  pipeline:
    - action: "%s"
      params:
        mode: "test"
`, filepath.ToSlash(srcPath), filepath.ToSlash(tplPath), filepath.ToSlash(aggWasmPath), filepath.ToSlash(stepWasmPath))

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
	if cfg.From.Delimiter != ";" || cfg.To.Delimiter != "|" {
		t.Errorf("expected delimiters ';' and '|', got %q and %q", cfg.From.Delimiter, cfg.To.Delimiter)
	}
	if cfg.To.Aggregate != filepath.ToSlash(aggWasmPath) {
		t.Errorf("expected aggregate '%s', got '%s'", filepath.ToSlash(aggWasmPath), cfg.To.Aggregate)
	}
}

func TestValidateNativeActionsSchema(t *testing.T) {
	yamlContent := `
from:
  - "data/*.json"
to:
  file: "out.json"
  pipeline:
    - action: filter
      params:
        condition: "age >= 18"
    - action: compute
      params:
        field: "full_name"
        expression: "first_name + ' ' + last_name"
    - action: dedup
      params:
        field: "email"
        keep: "first"
    - action: dedup
      params:
        fields: ["tenant_id", "user_id"]
        keep: "last"
    - action: sort
      params:
        field: "full_name"
        order: "asc"
`
	if err := ValidateSchema([]byte(yamlContent)); err != nil {
		t.Fatalf("expected valid pipeline with native actions, got error: %v", err)
	}
}

func TestLoadErrors(t *testing.T) {
	tmpDir := t.TempDir()

	// Fichier source valide utilisé pour tester les erreurs ultérieures de validateSemantics
	existingSrc := filepath.Join(tmpDir, "existing.json")
	if err := os.WriteFile(existingSrc, []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}
	existingSrcSlash := filepath.ToSlash(existingSrc)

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
			name: "source file not found",
			yaml: `
from: ["/path/not_found/*.json"]
to:
  file: "out.json"
`,
			errContains: "source file not found",
		},
		{
			name: "invalid source glob pattern",
			yaml: `
from: ["[unclosed-glob"]
to:
  file: "out.json"
`,
			errContains: "invalid source glob pattern",
		},
		{
			name: "template not found",
			yaml: fmt.Sprintf(`
from: ["%s"]
to:
  file: "out.json"
  template: "/path/not_found/template.tmpl"
`, existingSrcSlash),
			errContains: "template file not found",
		},
		{
			name: "plugin aggregate not found",
			yaml: fmt.Sprintf(`
from: ["%s"]
to:
  file: "out.json"
  aggregate: "/path/not_found/agg.wasm"
`, existingSrcSlash),
			errContains: "aggregation plugin not found",
		},
		{
			name: "plugin pipeline not found",
			yaml: fmt.Sprintf(`
from: ["%s"]
to:
  file: "out.json"
  pipeline:
    - action: "/path/not_found/mask.wasm"
`, existingSrcSlash),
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
		{
			name: "filter action with no condition parameter",
			yaml: "from: [a.json]\nto:\n  file: out.json\n  pipeline:\n    - action: filter\n      params: {}\n",
		},
		{
			name: "compute action missing expression parameter",
			yaml: "from: [a.json]\nto:\n  file: out.json\n  pipeline:\n    - action: compute\n      params:\n        field: total\n",
		},
		{
			name: "dedup action missing field or fields",
			yaml: "from: [a.json]\nto:\n  file: out.json\n  pipeline:\n    - action: dedup\n      params:\n        keep: first\n",
		},
		{
			name: "dedup action invalid keep value",
			yaml: "from: [a.json]\nto:\n  file: out.json\n  pipeline:\n    - action: dedup\n      params:\n        field: email\n        keep: invalid\n",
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

func TestLoad_FormatsValidAndMissing(t *testing.T) {
	tmpDir := t.TempDir()

	// Fichier source fictif pour passer la validation de `from`
	srcFile := filepath.Join(tmpDir, "input.parquet")
	if err := os.WriteFile(srcFile, []byte("dummy"), 0o600); err != nil {
		t.Fatal(err)
	}

	// 1. Cas passant : le plugin .wasm existe
	wasmFile := filepath.Join(tmpDir, "parquet.wasm")
	if err := os.WriteFile(wasmFile, []byte("wasm-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	validCfgPath := filepath.Join(tmpDir, "valid.yaml")
	validYAML := fmt.Sprintf(`
formats:
  - .parquet: %q
from:
  - %q
to:
  file: "out.json"
`, wasmFile, srcFile)
	if err := os.WriteFile(validCfgPath, []byte(validYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(validCfgPath)
	if err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
	if len(cfg.Formats) != 1 || cfg.Formats[0][".parquet"] != wasmFile {
		t.Fatalf("unexpected formats parsed: %+v", cfg.Formats)
	}

	// 2. Cas d'erreur : le plugin .wasm est introuvable (couvre le `return fmt.Errorf(...)`)
	missingWasm := filepath.Join(tmpDir, "missing.wasm")
	invalidCfgPath := filepath.Join(tmpDir, "invalid.yaml")
	invalidYAML := fmt.Sprintf(`
formats:
  - .parquet: %q
from:
  - %q
to:
  file: "out.json"
`, missingWasm, srcFile)
	if err := os.WriteFile(invalidCfgPath, []byte(invalidYAML), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(invalidCfgPath); err == nil {
		t.Fatal("expected error when format wasm plugin does not exist, got nil")
	}
}
