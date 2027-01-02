package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/template"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

//go:embed schema.json
var schemaBytes []byte

var (
	yamlUnmarshal = yaml.Unmarshal
	jsonUnmarshal = jsonschema.UnmarshalJSON
	schemaURL     = "config.schema.json"
)

type Config struct {
	OnError        string              `yaml:"on_error"`         // "strict" (défaut) ou "tolerant"
	DeadLetterFile string              `yaml:"dead_letter_file"` // Optionnel (mode tolerant)
	Formats        []map[string]string `yaml:"formats"`          // Optionnel : ex. [{".parquet": "./plugins/parquet.wasm"}]
	From           FromConfig          `yaml:"from"`
	To             ToConfig            `yaml:"to"`
}

// FromConfig supporte une liste directe de fichiers/globs ou un objet { files, delimiter }.
type FromConfig struct {
	Files     []string `yaml:"files"`
	Delimiter string   `yaml:"delimiter"` // Optionnel (défaut ",")
}

// UnmarshalYAML permet de décoder 'from' soit depuis une liste YAML, soit depuis un objet { files, delimiter }.
func (f *FromConfig) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.SequenceNode {
		return value.Decode(&f.Files)
	}
	type rawFrom FromConfig
	return value.Decode((*rawFrom)(f))
}

type ToConfig struct {
	File      string       `yaml:"file"`
	Delimiter string       `yaml:"delimiter"` // Optionnel (défaut ",")
	Template  string       `yaml:"template"`  // Optionnel (fichier ou template inline Go text/template + Sprig)
	Aggregate string       `yaml:"aggregate"` // "append" (défaut), "merge", "upsert" ou plugin .wasm
	Pipeline  []StepConfig `yaml:"pipeline"`
}

type StepConfig struct {
	Action string         `yaml:"action"` // ex: "sort" ou "./plugins/custom.wasm"
	Params map[string]any `yaml:"params"` // paramètres libres transmis à l'action
}

// Load lit le fichier YAML, injecte les variables d'environnement, valide le schéma et applique les défauts.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("unable to read (%s): %w", path, err)
	}

	// 1. Expansion des variables d'environnement (${VAR})
	expanded := []byte(os.ExpandEnv(string(raw)))

	// 2. Validation syntaxique et structurelle via le JSON Schema embarqué
	if err := ValidateSchema(expanded); err != nil {
		return nil, err
	}

	// 3. Décodage vers la structure Config
	var cfg Config
	if err := yamlUnmarshal(expanded, &cfg); err != nil {
		return nil, fmt.Errorf("YAML decoding impossible: %w", err)
	}

	// 4. Application des valeurs par défaut
	if cfg.OnError == "" {
		cfg.OnError = "strict"
	}
	if cfg.To.Aggregate == "" {
		cfg.To.Aggregate = "append"
	}

	// 5. Validation sémantique (existence des fichiers sources, plugins Wasm et template fichier)
	if err := validateSemantics(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// ValidateSchema valide le contenu YAML brut par rapport à schema.json.
func ValidateSchema(rawYAML []byte) error {
	var doc any
	if err := yaml.Unmarshal(rawYAML, &doc); err != nil {
		return fmt.Errorf("invalid YAML syntax: %w", err)
	}

	schemaDoc, err := jsonUnmarshal(bytes.NewReader(schemaBytes))
	if err != nil {
		return fmt.Errorf("internal error reading the schema: %w", err)
	}

	c := jsonschema.NewCompiler()
	if err := c.AddResource(schemaURL, schemaDoc); err != nil {
		return fmt.Errorf("error adding resource to schema: %w", err)
	}

	sch, err := c.Compile(schemaURL)
	if err != nil {
		return fmt.Errorf("schema compilation error: %w", err)
	}

	if err := sch.Validate(doc); err != nil {
		return fmt.Errorf("schema validation failed:\n%w", err)
	}

	return nil
}

// validateSemantics vérifie que les fichiers externes référencés (sources, plugins .wasm, template fichier) existent bien.
func validateSemantics(cfg *Config) error {
	for _, entry := range cfg.Formats {
		for ext, wasmPath := range entry {
			if _, err := os.Stat(wasmPath); err != nil {
				return fmt.Errorf("format plugin not found for %s (%s): %w", ext, wasmPath, err)
			}
		}
	}

	for _, pattern := range cfg.From.Files {
		matches, err := doublestar.FilepathGlob(pattern)
		if err != nil {
			return fmt.Errorf("invalid source glob pattern (%s): %w", pattern, err)
		}
		if len(matches) == 0 {
			return fmt.Errorf("source file not found (%s)", pattern)
		}
	}

	if cfg.To.Template != "" && !template.IsInline(cfg.To.Template) {
		if _, err := os.Stat(cfg.To.Template); err != nil {
			return fmt.Errorf("template file not found (%s): %w", cfg.To.Template, err)
		}
	}

	if strings.HasSuffix(cfg.To.Aggregate, ".wasm") {
		if _, err := os.Stat(cfg.To.Aggregate); err != nil {
			return fmt.Errorf("aggregation plugin not found (%s): %w", cfg.To.Aggregate, err)
		}
	}

	for _, step := range cfg.To.Pipeline {
		if strings.HasSuffix(step.Action, ".wasm") {
			if _, err := os.Stat(step.Action); err != nil {
				return fmt.Errorf("WASM plugin not found (%s): %w", step.Action, err)
			}
		}
	}

	return nil
}
