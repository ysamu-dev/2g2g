package cmd

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/spf13/cobra"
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

	t.Run("level 0: list all sections by default", func(t *testing.T) {
		out, err := runList()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		for _, expected := range []string{
			"SUPPORTED FILE FORMATS",
			"NATIVE PIPELINE ACTIONS",
			"EXPRESSION SYNTAX (expr)",
		} {
			if !strings.Contains(out, expected) {
				t.Errorf("expected output to contain %q, got:\n%s", expected, out)
			}
		}
	})

	t.Run("level 1: list single category", func(t *testing.T) {
		outFormats, err := runList("formats")
		if err != nil || !strings.Contains(outFormats, "SUPPORTED FILE FORMATS") || strings.Contains(outFormats, "NATIVE PIPELINE ACTIONS") {
			t.Fatalf("unexpected output for 'list formats' (err=%v):\n%s", err, outFormats)
		}

		outActions, err := runList("actions")
		if err != nil || !strings.Contains(outActions, "NATIVE PIPELINE ACTIONS") || strings.Contains(outActions, "SUPPORTED FILE FORMATS") {
			t.Fatalf("unexpected output for 'list actions' (err=%v):\n%s", err, outActions)
		}

		outExpr, err := runList("expressions")
		if err != nil || !strings.Contains(outExpr, "EXPRESSION SYNTAX (expr)") || strings.Contains(outExpr, "SUPPORTED FILE FORMATS") {
			t.Fatalf("unexpected output for 'list expressions' (err=%v):\n%s", err, outExpr)
		}
	})

	t.Run("level 2: list <category> <item> routing", func(t *testing.T) {
		outSort, err := runList("actions", "sort")
		if err != nil || !strings.Contains(outSort, "ACTION: sort") {
			t.Fatalf("unexpected output for 'list actions sort' (err=%v):\n%s", err, outSort)
		}

		outToml, err := runList("formats", "toml")
		if err != nil || !strings.Contains(outToml, "FORMAT: toml (.toml)") {
			t.Fatalf("unexpected output for 'list formats toml' (err=%v):\n%s", err, outToml)
		}

		outOps, err := runList("expressions", "operators")
		if err != nil || !strings.Contains(outOps, "EXPRESSION OPERATORS (expr)") {
			t.Fatalf("unexpected output for 'list expressions operators' (err=%v):\n%s", err, outOps)
		}
	})

	t.Run("shell completion routing", func(t *testing.T) {
		cats, dir := completeListArgs(listCmd, nil, "")
		if dir != cobra.ShellCompDirectiveNoFileComp || len(cats) != 3 {
			t.Errorf("expected 3 category completions, got %v (dir=%v)", cats, dir)
		}

		if acts, _ := completeListArgs(listCmd, []string{"actions"}, ""); len(acts) < 15 {
			t.Errorf("expected action completions, got %v", acts)
		}
		if fmts, _ := completeListArgs(listCmd, []string{"formats"}, ""); len(fmts) < 8 {
			t.Errorf("expected format completions, got %v", fmts)
		}
		if exps, _ := completeListArgs(listCmd, []string{"expressions"}, ""); len(exps) != 3 {
			t.Errorf("expected 3 expression completions, got %v", exps)
		}
		if extra, _ := completeListArgs(listCmd, []string{"actions", "sort"}, ""); len(extra) != 0 {
			t.Errorf("expected no completion after 2nd arg, got %v", extra)
		}
	})

	t.Run("invalid arguments -> code 2", func(t *testing.T) {
		invalidCases := [][]string{
			{"unknown"},
			{"actions", "nonexistent_action"},
			{"formats", "unknown_ext"},
			{"expressions", "unknown_topic"},
			{"formats", "json", "extra_arg"},
		}
		for _, args := range invalidCases {
			_, err := runList(args...)
			var exitErr *ExitError
			if !errors.As(err, &exitErr) || exitErr.Code != 2 {
				t.Errorf("expected ExitError(2) for args %v, got: %v", args, err)
			}
		}
	})
}
