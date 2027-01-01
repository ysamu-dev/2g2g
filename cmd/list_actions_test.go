package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/engine/action"
	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"gopkg.in/yaml.v3"
)

func TestListActions(t *testing.T) {
	t.Run("all registered native actions have valid documentation and valid YAML examples", func(t *testing.T) {
		for _, name := range action.RegisteredNames() {
			if strings.HasPrefix(name, "custom_test_") {
				continue
			}
			doc, ok := nativeActionDocs[name]
			if !ok {
				t.Errorf("native action %q is registered in engine but missing from nativeActionDocs", name)
				continue
			}
			if doc.Summary == "" || doc.Description == "" {
				t.Errorf("action %q has empty summary or description", name)
			}
			if len(doc.Examples) == 0 {
				t.Errorf("action %q has no YAML examples", name)
			}
			for i, ex := range doc.Examples {
				var parsed any
				if err := yaml.Unmarshal([]byte(ex.YAML), &parsed); err != nil {
					t.Errorf("action %q example #%d (%s) has invalid YAML: %v\nYAML:\n%s", name, i+1, ex.Title, err, ex.YAML)
				}
			}
		}
	})

	t.Run("printActionDetail renders all documented actions cleanly", func(t *testing.T) {
		for name := range nativeActionDocs {
			var buf bytes.Buffer
			if err := printActionDetail(&buf, name); err != nil {
				t.Fatalf("unexpected error for action %q: %v", name, err)
			}
			out := buf.String()
			for _, section := range []string{"ACTION: " + name, "PARAMETERS", "EXAMPLES"} {
				if !strings.Contains(out, section) {
					t.Errorf("expected section %q in output for action %q, got:\n%s", section, name, out)
				}
			}
		}
	})

	t.Run("printActionDetail handles wasm and .wasm suffix", func(t *testing.T) {
		for _, query := range []string{"wasm", "./plugins/custom.wasm", "WASM"} {
			var buf bytes.Buffer
			if err := printActionDetail(&buf, query); err != nil {
				t.Fatalf("unexpected error for %q: %v", query, err)
			}
			if !strings.Contains(buf.String(), "ACTION: wasm") {
				t.Errorf("expected wasm doc for %q, got:\n%s", query, buf.String())
			}
		}
	})

	t.Run("printActionDetail handles undocumented custom registered action", func(t *testing.T) {
		action.Register("custom_test_action", func(_ context.Context, items []store.Item, _ map[string]any) ([]store.Item, error) {
			return items, nil
		})

		var overview bytes.Buffer
		printActions(&overview)
		if !strings.Contains(overview.String(), "- custom_test_action") {
			t.Errorf("expected custom action in overview, got:\n%s", overview.String())
		}

		var detail bytes.Buffer
		if err := printActionDetail(&detail, "custom_test_action"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(detail.String(), "ACTION: custom_test_action") {
			t.Errorf("unexpected detail output:\n%s", detail.String())
		}
	})

	t.Run("printActionDetail returns ExitError(2) on unknown action", func(t *testing.T) {
		var buf bytes.Buffer
		err := printActionDetail(&buf, "nonexistent_action")
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("availableActionCompletions includes native actions and wasm", func(t *testing.T) {
		completions := availableActionCompletions()
		if len(completions) < 16 {
			t.Errorf("expected at least 16 completions (15 native + wasm), got %d", len(completions))
		}
		foundSort := false
		foundWasm := false
		for _, c := range completions {
			if strings.HasPrefix(c, "sort\t") {
				foundSort = true
			}
			if strings.HasPrefix(c, "wasm\t") {
				foundWasm = true
			}
		}
		if !foundSort || !foundWasm {
			t.Errorf("missing expected completions (sort=%v, wasm=%v): %v", foundSort, foundWasm, completions)
		}
	})
}
