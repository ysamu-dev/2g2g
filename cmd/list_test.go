package cmd

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/internal/engine/action"
	"github.com/ysamu-dev/2g2g/internal/store"
)

func TestListCommand(t *testing.T) {
	runList := func(args ...string) (string, error) {
		resetFlags(t)
		var buf bytes.Buffer
		rootCmd.SetOut(&buf)
		t.Cleanup(func() { rootCmd.SetOut(nil) })

		rootCmd.SetArgs(append([]string{"list"}, args...))
		err := rootCmd.Execute()
		return buf.String(), err
	}

	t.Run("list all sections by default", func(t *testing.T) {
		out, err := runList()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, expected := range []string{
			"SUPPORTED FILE FORMATS",
			".csv",
			".ini",
			".json",
			".jsonl",
			".ndjson",
			".toml",
			".tsv",
			".xml",
			".yaml",
			".yml",
			"NATIVE PIPELINE ACTIONS",
			"coerce",
			"compute",
			"dedup",
			"fill",
			"filter",
			"flatten",
			"hash",
			"lookup",
			"mask",
			"omit",
			"pick",
			"rename",
			"sort",
			"summarize",
			"unwind",
			"EXPRESSION SYNTAX (expr)",
		} {
			if !strings.Contains(out, expected) {
				t.Errorf("expected output to contain %q, got:\n%s", expected, out)
			}
		}
	})

	t.Run("list formats only", func(t *testing.T) {
		out, err := runList("formats")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "SUPPORTED FILE FORMATS") || strings.Contains(out, "NATIVE PIPELINE ACTIONS") {
			t.Errorf("unexpected output for 'list formats':\n%s", out)
		}
	})

	t.Run("list actions only including undocumented custom action", func(t *testing.T) {
		action.Register("custom_test_action", func(_ context.Context, items []store.Item, _ map[string]any) ([]store.Item, error) {
			return items, nil
		})
		t.Cleanup(func() {
			// Nettoyage via suppression directe non nécessaire si isolé, mais garantit l'état propre
		})

		out, err := runList("actions")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "NATIVE PIPELINE ACTIONS") || !strings.Contains(out, "- custom_test_action") {
			t.Errorf("unexpected output for 'list actions':\n%s", out)
		}
		if strings.Contains(out, "SUPPORTED FILE FORMATS") {
			t.Errorf("formats section should not appear in 'list actions':\n%s", out)
		}
	})

	t.Run("list expressions only", func(t *testing.T) {
		out, err := runList("expressions")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !strings.Contains(out, "EXPRESSION SYNTAX (expr)") || strings.Contains(out, "SUPPORTED FILE FORMATS") {
			t.Errorf("unexpected output for 'list expressions':\n%s", out)
		}
	})

	t.Run("invalid category -> code 2", func(t *testing.T) {
		_, err := runList("unknown")
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("too many arguments -> code 2", func(t *testing.T) {
		_, err := runList("formats", "actions")
		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})
}
