package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCommand(t *testing.T) {
	resetFlags(t)
	tmpDir := t.TempDir()

	srcFile := filepath.Join(tmpDir, "input.json")
	outFile := filepath.Join(tmpDir, "output.json")
	if err := os.WriteFile(srcFile, []byte(`[{"name": "Alice"}]`), 0o644); err != nil {
		t.Fatal(err)
	}

	corruptedSrc := filepath.Join(tmpDir, "corrupted.json")
	if err := os.WriteFile(corruptedSrc, []byte(`{invalid-json`), 0o644); err != nil {
		t.Fatal(err)
	}

	validCfg := filepath.Join(tmpDir, "run_valid.yaml")
	yamlValid := fmt.Sprintf("from:\n  - \"%s\"\nto:\n  file: \"%s\"\n", filepath.ToSlash(srcFile), filepath.ToSlash(outFile))
	if err := os.WriteFile(validCfg, []byte(yamlValid), 0o644); err != nil {
		t.Fatal(err)
	}

	invalidCfg := filepath.Join(tmpDir, "run_invalid.yaml")
	if err := os.WriteFile(invalidCfg, []byte("to:\n  file: out.json\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Config valide sémantiquement mais dont le fichier source JSON est corrompu -> échoue dans engine.Run (code 1)
	engineFailCfg := filepath.Join(tmpDir, "run_engine_fail.yaml")
	yamlEngineFail := fmt.Sprintf("from:\n  - \"%s\"\nto:\n  file: \"%s\"\n", filepath.ToSlash(corruptedSrc), filepath.ToSlash(outFile))
	if err := os.WriteFile(engineFailCfg, []byte(yamlEngineFail), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("successful complete execution", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", validCfg, "--dry-run", "--max-memory", "128", "-v"})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("expected run success, got: %v", err)
		}
	})

	t.Run("successful execution with --limit and inline --to-template", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{
			"run", validCfg,
			"--dry-run",
			"--limit", "1",
			"--to-template", `{"user": {{ toJson .name }}}`,
		})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("expected run success with --limit and inline --to-template, got: %v", err)
		}
	})

	t.Run("successful execution with --to-template file", func(t *testing.T) {
		resetFlags(t)
		tmplFile := filepath.Join(tmpDir, "cli_template.tmpl")
		if err := os.WriteFile(tmplFile, []byte(`{"cli_user": {{ toJson .name }}}`), 0o644); err != nil {
			t.Fatal(err)
		}

		rootCmd.SetArgs([]string{
			"run", validCfg,
			"--to-template", tmplFile,
		})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("expected run success with --to-template file, got: %v", err)
		}

		got, err := os.ReadFile(outFile)
		if err != nil {
			t.Fatalf("expected output file to be written: %v", err)
		}
		if !strings.Contains(string(got), `"cli_user": "Alice"`) {
			t.Errorf("unexpected rendered file content: %q", string(got))
		}
	})

	t.Run("negative --limit -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", validCfg, "--limit", "-1"})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2) for negative --limit, got: %v", err)
		}
	})

	t.Run("missing argument -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run"})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("invalid configuration -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", invalidCfg})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("engine execution failure -> code 1", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", engineFailCfg})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 1 {
			t.Errorf("expected ExitError(1), got: %v", err)
		}
	})

	t.Run("missing --to-template file -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", validCfg, "--to-template", "/not/found/template.tmpl"})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2) for missing --to-template file, got: %v", err)
		}
	})
}
