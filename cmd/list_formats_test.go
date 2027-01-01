package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/format"
	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"gopkg.in/yaml.v3"
)

type customTestCodec struct{}

func (customTestCodec) Parse(_ []byte) ([]store.Item, error)     { return nil, nil }
func (customTestCodec) Serialize(_ []store.Item) ([]byte, error) { return nil, nil }

func TestListFormats(t *testing.T) {
	t.Run("all supported extensions map to valid format docs and valid YAML examples", func(t *testing.T) {
		for _, ext := range format.SupportedExtensions() {
			key := strings.TrimPrefix(strings.ToLower(ext), ".")
			canonical, ok := formatAliases[key]
			if !ok {
				t.Errorf("supported extension %q is missing from formatAliases", ext)
				continue
			}
			doc, docOK := nativeFormatDocs[canonical]
			if !docOK {
				t.Errorf("canonical format %q (from %q) is missing from nativeFormatDocs", canonical, ext)
				continue
			}
			var parsed any
			if err := yaml.Unmarshal([]byte(doc.Example), &parsed); err != nil {
				t.Errorf("format %q example has invalid YAML: %v\nYAML:\n%s", canonical, err, doc.Example)
			}
		}
	})

	t.Run("printFormatDetail accepts with dot, without dot, and uppercase", func(t *testing.T) {
		for _, query := range []string{"toml", ".toml", "TOML", ".TOML"} {
			var buf bytes.Buffer
			if err := printFormatDetail(&buf, query); err != nil {
				t.Fatalf("unexpected error for %q: %v", query, err)
			}
			out := buf.String()
			for _, expected := range []string{"FORMAT: toml (.toml)", "BEHAVIOR", "EXAMPLE"} {
				if !strings.Contains(out, expected) {
					t.Errorf("expected %q in output for %q, got:\n%s", expected, query, out)
				}
			}
		}
	})

	t.Run("printFormatDetail resolves aliases (yml -> yaml, ndjson -> jsonl)", func(t *testing.T) {
		cases := map[string]string{
			"yml":     "FORMAT: yaml (.yaml, .yml)",
			".yml":    "FORMAT: yaml (.yaml, .yml)",
			"ndjson":  "FORMAT: jsonl (.jsonl, .ndjson)",
			".ndjson": "FORMAT: jsonl (.jsonl, .ndjson)",
		}
		for query, expectedHeader := range cases {
			var buf bytes.Buffer
			if err := printFormatDetail(&buf, query); err != nil {
				t.Fatalf("unexpected error for alias %q: %v", query, err)
			}
			if !strings.Contains(buf.String(), expectedHeader) {
				t.Errorf("expected %q for alias %q, got:\n%s", expectedHeader, query, buf.String())
			}
		}
	})

	t.Run("printFormatDetail displays CONFIGURATION OPTIONS when defined", func(t *testing.T) {
		var buf bytes.Buffer
		if err := printFormatDetail(&buf, "csv"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(buf.String(), "CONFIGURATION OPTIONS") {
			t.Errorf("expected CONFIGURATION OPTIONS for csv, got:\n%s", buf.String())
		}
	})

	t.Run("printFormatDetail handles undocumented custom registered format", func(t *testing.T) {
		format.Register(customTestCodec{}, ".customfmt")

		var buf bytes.Buffer
		if err := printFormatDetail(&buf, "customfmt"); err != nil {
			t.Fatalf("unexpected error for custom format: %v", err)
		}
		if !strings.Contains(buf.String(), "FORMAT: .customfmt") {
			t.Errorf("unexpected output for custom format:\n%s", buf.String())
		}
	})

	t.Run("printFormatDetail returns ExitError(2) on unknown format", func(t *testing.T) {
		var buf bytes.Buffer
		err := printFormatDetail(&buf, "parquet")
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("availableFormatCompletions returns canonical formats", func(t *testing.T) {
		completions := availableFormatCompletions()
		if len(completions) != len(nativeFormatDocs) {
			t.Errorf("expected %d format completions, got %d", len(nativeFormatDocs), len(completions))
		}
	})
}
