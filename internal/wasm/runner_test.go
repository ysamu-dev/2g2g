package wasm

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	extism "github.com/extism/go-sdk"
)

// minimalValidWasm est un module WebAssembly v1 valide vide (magic + version).
// extism.NewPlugin le charge sans erreur, mais il n'exporte aucune fonction.
var minimalValidWasm = []byte{0x00, 0x61, 0x73, 0x6d, 0x01, 0x00, 0x00, 0x00}

func wasmSection(id byte, content []byte) []byte {
	sec := []byte{id, byte(len(content))}
	return append(sec, content...)
}

// buildExtismMockWasm génère un binaire WebAssembly pur compatible avec le protocole
// hôte Extism (alloc, output_set, mémoire linéaire exportée "memory", et fonction
// exportée "transform" qui alloue un buffer via Extism et renvoie 0).
func buildExtismMockWasm(returnPayload string) []byte {
	payload := []byte(returnPayload)
	pLen := byte(len(payload))

	typeSec := wasmSection(0x01, []byte{
		0x03,
		0x60, 0x01, 0x7e, 0x01, 0x7e,
		0x60, 0x02, 0x7e, 0x7e, 0x00,
		0x60, 0x00, 0x01, 0x7f,
	})

	importSec := wasmSection(0x02, []byte{
		0x02,
		0x0f, 'e', 'x', 't', 'i', 's', 'm', ':', 'h', 'o', 's', 't', '/', 'e', 'n', 'v',
		0x05, 'a', 'l', 'l', 'o', 'c',
		0x00, 0x00,
		0x0f, 'e', 'x', 't', 'i', 's', 'm', ':', 'h', 'o', 's', 't', '/', 'e', 'n', 'v',
		0x0a, 'o', 'u', 't', 'p', 'u', 't', '_', 's', 'e', 't',
		0x00, 0x01,
	})

	funcSec := wasmSection(0x03, []byte{0x01, 0x02})
	memSec := wasmSection(0x05, []byte{0x01, 0x00, 0x01})

	exportSec := wasmSection(0x07, []byte{
		0x02,
		0x06, 'm', 'e', 'm', 'o', 'r', 'y', 0x02, 0x00,
		0x09, 't', 'r', 'a', 'n', 's', 'f', 'o', 'r', 'm', 0x00, 0x02,
	})

	body := []byte{
		0x01, 0x01, 0x7e,
		0x42, pLen,
		0x10, 0x00,
		0x22, 0x00,
		0xa7,
		0x41, 0x80, 0x08,
		0x41, pLen,
		0xfc, 0x0a, 0x00, 0x00,
		0x20, 0x00,
		0x42, pLen,
		0x10, 0x01,
		0x41, 0x00,
		0x0b,
	}
	codeBody := append([]byte{0x01, byte(len(body))}, body...)
	codeSec := wasmSection(0x0a, codeBody)

	dataBody := append([]byte{
		0x01,
		0x00,
		0x41, 0x80, 0x08, 0x0b,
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

	t.Run("WASM file does not exist", func(t *testing.T) {
		_, err := RunTransform(ctx, filepath.Join(tmpDir, "inexistant.wasm"), items, nil)
		if err == nil || !strings.Contains(err.Error(), "loading Wasm plugin") {
			t.Errorf("expected loading error, got: %v", err)
		}
	})

	t.Run("corrupted WASM file", func(t *testing.T) {
		badWasm := filepath.Join(tmpDir, "corrupted.wasm")
		if err := os.WriteFile(badWasm, []byte("not a valid wasm binary"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := RunTransform(ctx, badWasm, items, nil)
		if err == nil || !strings.Contains(err.Error(), "loading Wasm plugin") {
			t.Errorf("expected loading error, got: %v", err)
		}
	})

	emptyWasmPath := filepath.Join(tmpDir, "empty.wasm")
	if err := os.WriteFile(emptyWasmPath, minimalValidWasm, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("JSON input encoding error", func(t *testing.T) {
		invalidParams := map[string]any{"bad": math.NaN()}
		_, err := RunTransform(ctx, emptyWasmPath, items, invalidParams)
		if err == nil || !strings.Contains(err.Error(), "WASM input encoding") {
			t.Errorf("expected JSON encoding error, got: %v", err)
		}
	})

	t.Run("execution error: missing 'transform' function", func(t *testing.T) {
		_, err := RunTransform(ctx, emptyWasmPath, items, nil)
		if err == nil || !strings.Contains(err.Error(), "WASM plugin execution") {
			t.Errorf("expected Wasm runtime error, got: %v", err)
		}
	})

	t.Run("decoding error: invalid JSON output from the plugin", func(t *testing.T) {
		invalidOutWasm := filepath.Join(tmpDir, "invalid_out.wasm")
		if err := os.WriteFile(invalidOutWasm, buildExtismMockWasm("{not-valid-json"), 0o644); err != nil {
			t.Fatal(err)
		}

		_, err := RunTransform(ctx, invalidOutWasm, items, map[string]any{"k": "v"})
		if err == nil || !strings.Contains(err.Error(), "WASM output decoding") {
			t.Errorf("expected WASM output decoding error, got: %v", err)
		}
	})
}

func TestRunTransformWithExamplePlugin(t *testing.T) {
	wasmPath := filepath.Join("..", "..", "examples", "plugins", "mask.wasm")
	if _, err := os.Stat(wasmPath); os.IsNotExist(err) {
		t.Skip("missing plugin examples/plugins/mask.wasm: Wasm test ignored")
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
		t.Fatalf("execution of the mask.wasm plugin failed: %v", err)
	}

	if len(res) != 1 || res[0]["email"] != "[MASKED]" {
		t.Errorf("expected email '[MASKED]', got: %+v", res)
	}
	if res[0]["name"] != "Alice" {
		t.Errorf("the 'name' field should not have been modified.: %+v", res[0])
	}
}

func TestRunParseAndSerialize(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	emptyWasmPath := filepath.Join(tmpDir, "empty.wasm")
	if err := os.WriteFile(emptyWasmPath, minimalValidWasm, 0o600); err != nil {
		t.Fatal(err)
	}

	// --- Tests RunParse ---
	t.Run("RunParse: missing plugin", func(t *testing.T) {
		if _, err := RunParse(ctx, filepath.Join(tmpDir, "missing.wasm"), []byte("raw")); err == nil {
			t.Fatal("expected loading error")
		}
	})

	t.Run("RunParse: missing 'parse' export", func(t *testing.T) {
		if _, err := RunParse(ctx, emptyWasmPath, []byte("raw")); err == nil {
			t.Fatal("expected execution error")
		}
	})

	t.Run("RunParse: invalid JSON output", func(t *testing.T) {
		orig := callPluginFunc
		callPluginFunc = func(_ *extism.Plugin, fnName string, _ []byte) (uint32, []byte, error) {
			if fnName != "parse" {
				t.Fatalf("expected fnName 'parse', got %q", fnName)
			}
			return 0, []byte("{not-valid-json"), nil
		}
		defer func() { callPluginFunc = orig }()

		if _, err := RunParse(ctx, emptyWasmPath, []byte("raw")); err == nil {
			t.Fatal("expected JSON decoding error")
		}
	})

	t.Run("RunParse: nominal success", func(t *testing.T) {
		orig := callPluginFunc
		callPluginFunc = func(_ *extism.Plugin, fnName string, input []byte) (uint32, []byte, error) {
			if fnName != "parse" || string(input) != "dummy-parquet-bytes" {
				t.Fatalf("unexpected call args: fn=%q input=%q", fnName, string(input))
			}
			return 0, []byte(`[{"id":1,"name":"Alice"}]`), nil
		}
		defer func() { callPluginFunc = orig }()

		items, err := RunParse(ctx, emptyWasmPath, []byte("dummy-parquet-bytes"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(items) != 1 || items[0]["name"] != "Alice" {
			t.Fatalf("unexpected parsed items: %+v", items)
		}
	})

	// --- Tests RunSerialize ---
	t.Run("RunSerialize: missing plugin", func(t *testing.T) {
		if _, err := RunSerialize(ctx, filepath.Join(tmpDir, "missing.wasm"), nil); err == nil {
			t.Fatal("expected loading error")
		}
	})

	t.Run("RunSerialize: JSON input encoding error", func(t *testing.T) {
		badItems := []store.Item{{"bad": math.NaN()}}
		if _, err := RunSerialize(ctx, emptyWasmPath, badItems); err == nil {
			t.Fatal("expected JSON encoding error")
		}
	})

	t.Run("RunSerialize: missing 'serialize' export", func(t *testing.T) {
		if _, err := RunSerialize(ctx, emptyWasmPath, []store.Item{{"id": 1}}); err == nil {
			t.Fatal("expected execution error")
		}
	})

	t.Run("RunSerialize: nominal success", func(t *testing.T) {
		orig := callPluginFunc
		callPluginFunc = func(_ *extism.Plugin, fnName string, _ []byte) (uint32, []byte, error) {
			if fnName != "serialize" {
				t.Fatalf("expected fnName 'serialize', got %q", fnName)
			}
			return 0, []byte("PAR1-MOCK"), nil
		}
		defer func() { callPluginFunc = orig }()

		out, err := RunSerialize(ctx, emptyWasmPath, []store.Item{{"id": 1}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if string(out) != "PAR1-MOCK" {
			t.Fatalf("expected 'PAR1-MOCK', got %q", string(out))
		}
	})
}
