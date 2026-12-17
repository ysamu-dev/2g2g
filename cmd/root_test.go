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
		limit = 0
		toTemplate = ""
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
