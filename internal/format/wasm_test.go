package format

import (
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestWasmCodec_ParseAndSerialize(t *testing.T) {
	codec := NewWasmCodec("nonexistent_plugin.wasm")

	if _, err := codec.Parse([]byte("raw")); err == nil {
		t.Fatal("expected error from Parse with nonexistent wasm, got nil")
	}

	if _, err := codec.Serialize([]store.Item{{"id": 1}}); err == nil {
		t.Fatal("expected error from Serialize with nonexistent wasm, got nil")
	}
}
