package wasm

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	extism "github.com/extism/go-sdk"
)

type Envelope struct {
	Data   any            `json:"data"`
	Params map[string]any `json:"params"`
}

// RunTransform charge le plugin .wasm et appelle sa fonction exportée "transform".
func RunTransform(ctx context.Context, wasmPath string, items []store.Item, params map[string]any) ([]store.Item, error) {
	manifest := extism.Manifest{
		Wasm: []extism.Wasm{
			extism.WasmFile{Path: wasmPath},
		},
	}

	config := extism.PluginConfig{
		EnableWasi: true,
	}

	plugin, err := extism.NewPlugin(ctx, manifest, config, []extism.HostFunction{})
	if err != nil {
		return nil, fmt.Errorf("loading Wasm plugin (%s): %w", wasmPath, err)
	}
	defer func() { _ = plugin.Close(ctx) }()

	// Préparation de l'enveloppe d'entrée JSON
	if params == nil {
		params = make(map[string]any)
	}
	payload, err := json.Marshal(Envelope{
		Data:   items,
		Params: params,
	})
	if err != nil {
		return nil, fmt.Errorf("WASM input encoding: %w", err)
	}

	// Appel de la fonction exportée "transform"
	exitCode, outBytes, err := plugin.Call("transform", payload)
	if err != nil {
		return nil, fmt.Errorf("WASM plugin execution (%s, code %d): %w", wasmPath, exitCode, err)
	}

	// Décodage de la sortie JSON vers []store.Item
	var result []store.Item
	if err := json.Unmarshal(outBytes, &result); err != nil {
		return nil, fmt.Errorf("WASM output decoding (%s): %w", wasmPath, err)
	}

	return result, nil
}
