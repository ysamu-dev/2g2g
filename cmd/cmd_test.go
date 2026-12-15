package cmd

import (
	"errors"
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
	inner := errors.New("erreur sous-jacente")
	exitErr := &ExitError{Code: 2, Err: inner}

	if exitErr.Error() != "erreur sous-jacente" {
		t.Errorf("Error() attendu 'erreur sous-jacente', obtenu '%s'", exitErr.Error())
	}
	if !errors.Is(exitErr, inner) {
		t.Error("Unwrap() devrait exposer l'erreur sous-jacente")
	}
}

func TestFlagErrorFunc(t *testing.T) {
	resetFlags(t)
	rootCmd.SetArgs([]string{"--flag-inconnu"})

	err := rootCmd.Execute()
	if err == nil {
		t.Fatal("attendu une erreur pour un flag inconnu")
	}

	var exitErr *ExitError
	if !errors.As(err, &exitErr) || exitErr.Code != 2 {
		t.Errorf("attendu ExitError avec Code 2, obtenu : %v", err)
	}
}

func TestValidateCommand(t *testing.T) {
	resetFlags(t)
	tmpDir := t.TempDir()

	validCfg := filepath.Join(tmpDir, "valid.yaml")
	if err := os.WriteFile(validCfg, []byte("from: [a.json]\nto:\n  file: out.json\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	invalidCfg := filepath.Join(tmpDir, "invalid.yaml")
	if err := os.WriteFile(invalidCfg, []byte("from: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("succès avec --verbose", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"validate", validCfg, "--verbose"})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("attendu succès validate, obtenu : %v", err)
		}
	})

	t.Run("argument manquant -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"validate"})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("attendu ExitError(2), obtenu : %v", err)
		}
	})

	t.Run("configuration invalide -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"validate", invalidCfg})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("attendu ExitError(2), obtenu : %v", err)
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

	validCfg := filepath.Join(tmpDir, "run_valid.yaml")
	yamlValid := "from:\n  - \"" + filepath.ToSlash(srcFile) + "\"\nto:\n  file: \"" + filepath.ToSlash(outFile) + "\"\n"
	if err := os.WriteFile(validCfg, []byte(yamlValid), 0o644); err != nil {
		t.Fatal(err)
	}

	invalidCfg := filepath.Join(tmpDir, "run_invalid.yaml")
	if err := os.WriteFile(invalidCfg, []byte("to:\n  file: out.json\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Config valide au niveau schéma mais avec un glob invalide qui échoue dans engine.Run
	engineFailCfg := filepath.Join(tmpDir, "run_engine_fail.yaml")
	yamlEngineFail := "from:\n  - \"[unclosed-glob\"\nto:\n  file: \"" + filepath.ToSlash(outFile) + "\"\n"
	if err := os.WriteFile(engineFailCfg, []byte(yamlEngineFail), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("succès exécution complète", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", validCfg, "--dry-run", "--max-memory", "128", "-v"})
		if err := rootCmd.Execute(); err != nil {
			t.Fatalf("attendu succès run, obtenu : %v", err)
		}
	})

	t.Run("argument manquant -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run"})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("attendu ExitError(2), obtenu : %v", err)
		}
	})

	t.Run("configuration invalide -> code 2", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", invalidCfg})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 2 {
			t.Errorf("attendu ExitError(2), obtenu : %v", err)
		}
	})

	t.Run("échec exécution moteur -> code 1", func(t *testing.T) {
		resetFlags(t)
		rootCmd.SetArgs([]string{"run", engineFailCfg})
		err := rootCmd.Execute()

		var exitErr *ExitError
		if !errors.As(err, &exitErr) || exitErr.Code != 1 {
			t.Errorf("attendu ExitError(1), obtenu : %v", err)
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
	validCfg := filepath.Join(tmpDir, "valid.yaml")
	_ = os.WriteFile(validCfg, []byte("from: [a.json]\nto:\n  file: out.json\n"), 0o644)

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
				t.Fatalf("erreur inattendue sous-processus : %v", err)
			}
		}
		return exitCode, stdout.String(), stderr.String()
	}

	t.Run("code 0 sur validation réussie et silence par défaut", func(t *testing.T) {
		code, stdout, stderr := runSubprocess("validate", validCfg)
		if code != 0 {
			t.Errorf("attendu code 0, obtenu %d (stderr: %s)", code, stderr)
		}
		if stdout != "" || stderr != "" {
			t.Errorf("attendu silence total sans -v, obtenu stdout=%q stderr=%q", stdout, stderr)
		}
	})

	t.Run("code 2 sur argument manquant", func(t *testing.T) {
		code, _, stderr := runSubprocess("validate")
		if code != 2 {
			t.Errorf("attendu code 2, obtenu %d", code)
		}
		if stderr == "" {
			t.Error("attendu message d'erreur sur stderr")
		}
	})

	t.Run("code 1 sur sous-commande inconnue (erreur Cobra générique)", func(t *testing.T) {
		code, _, stderr := runSubprocess("commande-inexistante")
		if code != 1 {
			t.Errorf("attendu code 1, obtenu %d", code)
		}
		if stderr == "" {
			t.Error("attendu message d'erreur sur stderr")
		}
	})
}
