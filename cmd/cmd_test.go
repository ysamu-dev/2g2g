package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// resetFlags restaure l'état initial des variables globales liées aux flags Cobra.
func resetFlags(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		verbose = false
		dryRun = false
		maxMemory = 256
		rootCmd.SetArgs(nil)
	})
}

func TestExitErrorMethods(t *testing.T) {
	inner := errors.New("underlying error")
	exitErr := &ExitError{Code: 2, Err: inner}

	if exitErr.Error() != "underlying error" {
		t.Errorf("Error() expected 'underlying error', got '%s'", exitErr.Error())
	}
	if !errors.Is(exitErr, inner) {
		t.Error("Unwrap() should expose the underlying error")
	}
}

func TestFlagErrorFunc(t *testing.T) {
	resetFlags(t)
	rootCmd.SetArgs([]string{"--unknown-flag"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("expected an error for an unknown flag")
	}

	var exitErr *ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Errorf("expected ExitError with Code 2, got: %v", err)
	}
}

func TestValidateCommand(t *testing.T) {
	resetFlags(t)
	tmpDir := t.TempDir()

	srcFile := filepath.Join(tmpDir, "a.json")
	if err := os.WriteFile(srcFile, []byte(`[]`), 0o644); err != nil {
		t.Fatal(err)
	}

	validCfg := filepath.Join(tmpDir, "valid.yaml")
	validContent := fmt.Sprintf("from:\n  - \"%s\"\nto:\n  file: out.json\n", filepath.ToSlash(srcFile))
	if err := os.WriteFile(validCfg, []byte(validContent), 0o644); err != nil {
		t.Fatal(err)
	}

	invalidCfg := filepath.Join(tmpDir, "invalid.yaml")
	if err := os.WriteFile(invalidCfg, []byte("from: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("success with --verbose", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"validate", validCfg, "--verbose"})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("expected validate success, got: %v", err)
		}
	})

	t.Run("missing argument -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"validate"})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})

	t.Run("invalid configuration -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"validate", invalidCfg})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("expected ExitError(2), got: %v", err)
		}
	})
}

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
}

// TestExecuteSubprocess vérifie Execute() et les vrais codes de sortie POSIX (0, 1, 2).
func TestExecuteSubprocess(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		args := strings.Split(os.Getenv("CLI_ARGS"), "|")
		if os.Getenv("CLI_ARGS") == "" {
			args = []string{}
		}
		os.Args = append([]string{"2g2g"}, args...)
		Execute()
		os.Exit(0)
	}

	tmpDir := t.TempDir()
	srcFile := filepath.Join(tmpDir, "a.json")
	_ = os.WriteFile(srcFile, []byte(`[]`), 0o644)

	validCfg := filepath.Join(tmpDir, "valid.yaml")
	validContent := fmt.Sprintf("from:\n  - \"%s\"\nto:\n  file: out.json\n", filepath.ToSlash(srcFile))
	_ = os.WriteFile(validCfg, []byte(validContent), 0o644)

	runSubprocess := func(cliArgs ...string) (int, string, string) {
		cmd := exec.Command(os.Args[0], "-test.run=TestExecuteSubprocess")
		cmd.Env = append(os.Environ(),
			"BE_CRASHER=1",
			"CLI_ARGS="+strings.Join(cliArgs, "|"),
		)
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()

		exitCode := 0
		if err != nil {
			var exitErr *exec.ExitError
			if errors.As(err, &exitErr) {
				exitCode = exitErr.ExitCode()
			} else {
				t.Fatalf("unexpected subprocess error: %v", err)
			}
		}
		return exitCode, stdout.String(), stderr.String()
	}

	t.Run("code 0 upon successful validation, and silent by default", func(t *testing.T) {
		code, stdout, stderr := runSubprocess("validate", validCfg)
		if code != 0 {
			t.Errorf("expected code 0, got %d (stderr: %s)", code, stderr)
		}
		if stdout != "" || stderr != "" {
			t.Errorf("total silence awaited, without -v, got stdout=%q stderr=%q", stdout, stderr)
		}
	})

	t.Run("code 2 for missing argument", func(t *testing.T) {
		code, _, stderr := runSubprocess("validate")
		if code != 2 {
			t.Errorf("expected code 2, got %d", code)
		}
		if stderr == "" {
			t.Error("expected error message on stderr")
		}
	})

	t.Run("code 1 on unknown subcommand (generic Cobra error)", func(t *testing.T) {
		code, _, stderr := runSubprocess("not-found-command")
		if code != 1 {
			t.Errorf("expected code 1, got %d", code)
		}
		if stderr == "" {
			t.Error("expected error message on stderr")
		}
	})
}
