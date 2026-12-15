package wasm

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"2g2g/internal/store"
)

// minimalValidWasm est un module WebAssembly v1 valide vide (magic + version).
// extism.NewPlugin le charge sans erreur, mais il n'exporte aucune fonction "transform".
var minimalValidWasm = []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

func wasmSection(id byte, content []byte) []byte {
	sec := []byte{id, byte(len(content))}
	return append(sec, content...)
}

// buildExtismMockWasm génère un binaire WebAssembly pur compatible avec le protocole
// hôte Extism (alloc, output_set, mémoire linéaire exportée "memory", et fonction
// exportée "transform" qui alloue un buffer via Extism, copie returnPayload dedans et renvoie 0).
func buildExtismMockWasm(returnPayload string) []byte {
	payload := []byte(returnPayload)
	pLen := byte(len(payload))

	// Section 1 (Type):
	//   type 0: (i64) -> (i64)       [extism alloc(length) -> offset]
	//   type 1: (i64, i64) -> ()   [extism output_set(offset, length)]
	//   type 2: () -> (i32)        [transform() -> exit_code]
	typeSec := wasmSection(0x01, []byte{
		0x03,                         // 3 types
		0x60, 0x01, 0x7e, 0x01, 0x7e, // func (i64) -> (i64)
		0x60, 0x02, 0x7e, 0x7e, 0x00, // func (i64, i64) -> ()
		0x60, 0x00, 0x01, 0x7f, // func () -> (i32)
	})

	// Section 2 (Import): extism:host/env.alloc (func 0) et output_set (func 1)
	importSec := wasmSection(0x02, []byte{
		0x02, // 2 imports
		0x0f, 'e', 'x', 't', 'i', 's', 'm', ':', 'h', 'o', 's', 't', '/', 'e', 'n', 'v',
		0x05, 'a', 'l', 'l', 'o', 'c',
		0x00, 0x00, // kind=func, type=0
		0x0f, 'e', 'x', 't', 'i', 's', 'm', ':', 'h', 'o', 's', 't', '/', 'e', 'n', 'v',
		0x0a, 'o', 'u', 't', 'p', 'u', 't', '_', 's', 'e', 't',
		0x00, 0x01, // kind=func, type=1
	})

	// Section 3 (Function): 1 fonction locale (transform, func 2) de type 2
	funcSec := wasmSection(0x03, []byte{0x01, 0x02})

	// Section 5 (Memory): 1 page mémoire (64 Ko)
	memSec := wasmSection(0x05, []byte{0x01, 0x00, 0x01})

	// Section 7 (Export): "memory" (mem 0) et "transform" (func 2)
	exportSec := wasmSection(0x07, []byte{
		0x02,
		0x06, 'm', 'e', 'm', 'o', 'r', 'y', 0x02, 0x00,
		0x09, 't', 'r', 'a', 'n', 's', 'f', 'o', 'r', 'm', 0x00, 0x02,
	})

	// Section 10 (Code):
	//   ptr = alloc(pLen)
	//   memory.copy(dst=i32(ptr), src=1024, len=pLen)
	//   output_set(ptr, pLen)
	//   return 0
	body := []byte{
		0x01, 0x01, 0x7e, // 1 local (index 0) de type i64 (ptr)
		0x42, pLen, // i64.const pLen
		0x10, 0x00, // call 0 (alloc) -> i64
		0x22, 0x00, // local.tee 0 (sauve ptr dans local 0 et le laisse sur la pile)
		0xa7,             // i32.wrap_i64 (dst)
		0x41, 0x80, 0x08, // i32.const 1024 (src)
		0x41, pLen, // i32.const pLen (size)
		0xfc, 0x0a, 0x00, 0x00, // memory.copy 0 0
		0x20, 0x00, // local.get 0 (ptr)
		0x42, pLen, // i64.const pLen
		0x10, 0x01, // call 1 (output_set)
		0x41, 0x00, // i32.const 0
		0x0b, // end
	}
	codeBody := append([]byte{0x01, byte(len(body))}, body...)
	codeSec := wasmSection(0x0a, codeBody)

	// Section 11 (Data): place payload à l'offset 1024 de la mémoire linéaire
	dataBody := append([]byte{
		0x01,                   // 1 segment actif
		0x00,                   // memory index 0
		0x41, 0x80, 0x08, 0x0b, // i32.const 1024, end
		pLen,
	}, payload...)
	dataSec := wasmSection(0x0b, dataBody)

	var wasm []byte
	wasm = append(wasm, minimalValidWasm...)
	wasm = append(wasm, typeSec...)
	wasm = append(wasm, importSec...)
	wasm = append(wasm, funcSec...)
	wasm = append(wasm, memSec...)
	wasm = append(wasm, exportSec...)
	wasm = append(wasm, codeSec...)
	wasm = append(wasm, dataSec...)
	return wasm
}

func TestRunTransformErrors(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	items := []store.Item{{"id": 1, "email": "alice@example.com"}}

	t.Run("fichier wasm inexistant", func(t *testing.T) {
		_, err := RunTransform(ctx, filepath.Join(tmpDir, "inexistant.wasm"), items, nil)
		if err == nil || !strings.Contains(err.Error(), "chargement plugin Wasm") {
			t.Errorf("attendu erreur de chargement, obtenu : %v", err)
		}
	})

	t.Run("fichier wasm corrompu", func(t *testing.T) {
		badWasm := filepath.Join(tmpDir, "corrupted.wasm")
		if err := os.WriteFile(badWasm, []byte("not a valid wasm binary"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := RunTransform(ctx, badWasm, items, nil)
		if err == nil || !strings.Contains(err.Error(), "chargement plugin Wasm") {
			t.Errorf("attendu erreur de chargement, obtenu : %v", err)
		}
	})

	emptyWasmPath := filepath.Join(tmpDir, "empty.wasm")
	if err := os.WriteFile(emptyWasmPath, minimalValidWasm, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("erreur encodage entrée JSON", func(t *testing.T) {
		// math.NaN() n'est pas sérialisable par encoding/json
		invalidParams := map[string]any{"bad": math.NaN()}
		_, err := RunTransform(ctx, emptyWasmPath, items, invalidParams)
		if err == nil || !strings.Contains(err.Error(), "encodage entrée Wasm") {
			t.Errorf("attendu erreur d'encodage JSON, obtenu : %v", err)
		}
	})

	t.Run("erreur exécution fonction transform manquante", func(t *testing.T) {
		_, err := RunTransform(ctx, emptyWasmPath, items, nil)
		if err == nil || !strings.Contains(err.Error(), "exécution plugin Wasm") {
			t.Errorf("attendu erreur d'exécution Wasm, obtenu : %v", err)
		}
	})

	t.Run("erreur décodage sortie JSON invalide du plugin", func(t *testing.T) {
		invalidOutWasm := filepath.Join(tmpDir, "invalid_out.wasm")
		if err := os.WriteFile(invalidOutWasm, buildExtismMockWasm("{not-valid-json"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := RunTransform(ctx, invalidOutWasm, items, map[string]any{"k": "v"})
		if err == nil || !strings.Contains(err.Error(), "décodage sortie Wasm") {
			t.Errorf("attendu erreur de décodage sortie Wasm, obtenu : %v", err)
		}
	})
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
