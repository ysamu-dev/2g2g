package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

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
