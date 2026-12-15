package main

import (
	"os"
	"strings"
	"testing"
)

func TestMainVersionFlag(t *testing.T) {
	origArgs := os.Args
	t.Cleanup(func() { os.Args = origArgs })

	os.Args = []string{"2g2g", "--version"}

	// Capture de stdout pour vérifier que main() exécute bien la CLI sans erreur
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	origStdout := os.Stdout
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = origStdout })

	main()

	_ = w.Close()
	buf := make([]byte, 256)
	n, _ := r.Read(buf)
	_ = r.Close()

	out := string(buf[:n])
	if !strings.Contains(out, "2g2g version") {
		t.Errorf("sortie --version inattendue : %q", out)
	}
}
