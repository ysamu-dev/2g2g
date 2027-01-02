package format

import (
	"context"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
	"github.com/ysamu-dev/2g2g/v2/internal/wasm"
)

// WasmCodec délègue le décodage et l'encodage d'un format personnalisé à un plugin WebAssembly Extism.
type WasmCodec struct {
	wasmPath string
}

// NewWasmCodec crée un codec adossé au module .wasm spécifié.
func NewWasmCodec(wasmPath string) *WasmCodec {
	return &WasmCodec{wasmPath: wasmPath}
}

func (w *WasmCodec) Parse(raw []byte) ([]store.Item, error) {
	return wasm.RunParse(context.Background(), w.wasmPath, raw)
}

func (w *WasmCodec) Serialize(items []store.Item) ([]byte, error) {
	return wasm.RunSerialize(context.Background(), w.wasmPath, items)
}
