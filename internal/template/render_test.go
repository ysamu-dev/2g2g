package template

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestRenderTemplate(t *testing.T) {
	items := []store.Item{
		{"full_name": "Alice Smith", "email": "ALICE@EXAMPLE.COM", "senior": true},
		{"full_name": "Bob Jones", "email": "BOB@EXAMPLE.COM", "senior": false},
	}

	t.Run("per-item inline template to Markdown/text", func(t *testing.T) {
		out, err := Render("- **{{ .full_name }}** ({{ .email | lower }})", "out/report.md", items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := "- **Alice Smith** (alice@example.com)\n- **Bob Jones** (bob@example.com)\n"
		if string(out) != expected {
			t.Errorf("expected:\n%q\ngot:\n%q", expected, string(out))
		}
	})

	t.Run("per-item inline template with empty items", func(t *testing.T) {
		out, err := Render("- {{ .full_name }}", "out/report.md", nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(out) != 0 {
			t.Errorf("expected empty output for empty items, got %q", string(out))
		}
	})

	t.Run("per-item template to valid JSON array", func(t *testing.T) {
		tmpl := `{"user": {{ toJson .full_name }}, "email": {{ toJson (.email | lower) }}, "senior": {{ .senior }}}`
		out, err := Render(tmpl, "out/users.json", items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(string(out), `"user": "Alice Smith"`) || !strings.Contains(string(out), `"email": "bob@example.com"`) {
			t.Errorf("unexpected JSON output:\n%s", string(out))
		}
	})

	t.Run("global range template from external file", func(t *testing.T) {
		tmplPath := filepath.Join(t.TempDir(), "global.tmpl")
		content := "# Users ({{ len . }})\n{{- range . }}\n* {{ .full_name }}\n{{- end }}\n"
		if err := os.WriteFile(tmplPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}

		out, err := Render(tmplPath, "out/summary.md", items)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		expected := "# Users (2)\n* Alice Smith\n* Bob Jones\n"
		if string(out) != expected {
			t.Errorf("expected:\n%q\ngot:\n%q", expected, string(out))
		}
	})

	t.Run("security: sprig env and expandenv are disabled", func(t *testing.T) {
		t.Setenv("SECRET_TOKEN", "top-secret")
		_, err := Render(`{{ env "SECRET_TOKEN" }}`, "out/leak.txt", items)
		if err == nil || !strings.Contains(err.Error(), `function "env" not defined`) {
			t.Errorf("expected undefined function error for env, got: %v", err)
		}
	})

	t.Run("error cases", func(t *testing.T) {
		// Fichier template introuvable
		if _, err := Render("/not/found/report.tmpl", "out.md", items); err == nil {
			t.Error("expected error when template file does not exist")
		}

		// Syntaxe template invalide
		if _, err := Render("{{ .unclosed", "out.md", items); err == nil {
			t.Error("expected parse error on invalid template syntax")
		}

		// Erreur d'exécution en mode global ({{ range }})
		if _, err := Render("{{ range . }}{{ fail \"boom\" }}{{ end }}", "out.md", items); err == nil {
			t.Error("expected execution error in global range mode")
		}

		// Erreur d'exécution en mode par élément
		if _, err := Render("{{ fail \"item-boom\" }}", "out.md", items); err == nil {
			t.Error("expected execution error in per-item mode")
		}

		// JSON invalide produit par un template vers .json
		if _, err := Render(`{"broken": {{ .full_name }}}`, "out.json", items); err == nil {
			t.Error("expected invalid JSON error when JSON template is unquoted")
		}
	})
}
