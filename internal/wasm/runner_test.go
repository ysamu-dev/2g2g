package wasm

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"2g2g/internal/store"
)

func TestRunTransformErrors(t *testing.T) {
	ctx := context.Background()
	items := []store.Item{{"id": 1, "email": "alice@example.com"}}

	// Cas 1 : Fichier .wasm inexistant
	_, err := RunTransform(ctx, filepath.Join(t.TempDir(), "inexistant.wasm"), items, nil)
	if err == nil {
		t.Error("une erreur était attendue pour un fichier .wasm inexistant")
	}

	// Cas 2 : Fichier .wasm corrompu (pas un binaire WebAssembly valide)
	badWasm := filepath.Join(t.TempDir(), "corrupted.wasm")
	if err := os.WriteFile(badWasm, []byte("not a valid wasm binary"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err = RunTransform(ctx, badWasm, items, nil)
	if err == nil {
		t.Error("une erreur était attendue pour un binaire .wasm invalide")
	}
}

func TestRunTransformWithExamplePlugin(t *testing.T) {
	wasmPath := filepath.Join("..", "..", "examples", "plugins", "mask.wasm")
	if _, err := os.Stat(wasmPath); os.IsNotExist(err) {
		t.Skip("plugin examples/plugins/mask.wasm absent : test Wasm ignoré")
	}

	ctx := context.Background()
	items := []store.Item{
		{"id": 1, "name": "Alice", "email": "alice@example.com"},
	}
	params := map[string]any{
		"fields":      []string{"email"},
		"replacement": "[MASKED]",
	}

	res, err := RunTransform(ctx, wasmPath, items, params)
	if err != nil {
		t.Fatalf("échec exécution du plugin mask.wasm : %v", err)
	}

	if len(res) != 1 || res[0]["email"] != "[MASKED]" {
		t.Errorf("attendu email '[MASKED]', obtenu : %+v", res)
	}
	if res[0]["name"] != "Alice" {
		t.Errorf("le champ 'name' n'aurait pas dû être modifié : %+v", res[0])
	}
}
