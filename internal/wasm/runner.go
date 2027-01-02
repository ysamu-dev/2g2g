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

var callPluginFunc = func(plugin *extism.Plugin, fnName string, input []byte) (uint32, []byte, error) {
	return plugin.Call(fnName, input)
}

func loadPlugin(ctx context.Context, wasmPath string) (*extism.Plugin, error) {
	manifest := extism.Manifest{
		Wasm: []extism.Wasm{
			extism.WasmFile{Path: wasmPath},
		},
	}

	config := extism.PluginConfig{
		EnableWasi: true,
	}

	return extism.NewPlugin(ctx, manifest, config, []extism.HostFunction{})
}

// RunTransform charge le plugin .wasm et appelle sa fonction exportée "transform".
func RunTransform(ctx context.Context, wasmPath string, items []store.Item, params map[string]any) ([]store.Item, error) {
	plugin, err := loadPlugin(ctx, wasmPath)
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
	exitCode, outBytes, err := callPluginFunc(plugin, "transform", payload)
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

// RunParse charge le plugin .wasm et appelle sa fonction exportée "parse".
// Il transmet les octets bruts du fichier et récupère une liste de store.Item JSON.
func RunParse(ctx context.Context, wasmPath string, raw []byte) ([]store.Item, error) {
	plugin, err := loadPlugin(ctx, wasmPath)
	if err != nil {
		return nil, fmt.Errorf("loading Wasm format plugin (%s): %w", wasmPath, err)
	}
	defer func() { _ = plugin.Close(ctx) }()

	exitCode, outBytes, err := callPluginFunc(plugin, "parse", raw)
	if err != nil {
		return nil, fmt.Errorf("WASM parse execution (%s, code %d): %w", wasmPath, exitCode, err)
	}

	var result []store.Item
	if err := json.Unmarshal(outBytes, &result); err != nil {
		return nil, fmt.Errorf("WASM parse output decoding (%s): %w", wasmPath, err)
	}

	return result, nil
}

// RunSerialize charge le plugin .wasm et appelle sa fonction exportée "serialize".
// Il transmet la liste de store.Item en JSON et récupère les octets bruts du fichier cible.
func RunSerialize(ctx context.Context, wasmPath string, items []store.Item) ([]byte, error) {
	plugin, err := loadPlugin(ctx, wasmPath)
	if err != nil {
		return nil, fmt.Errorf("loading Wasm format plugin (%s): %w", wasmPath, err)
	}
	defer func() { _ = plugin.Close(ctx) }()

	payload, err := json.Marshal(items)
	if err != nil {
		return nil, fmt.Errorf("WASM serialize input encoding: %w", err)
	}

	exitCode, outBytes, err := callPluginFunc(plugin, "serialize", payload)
	if err != nil {
		return nil, fmt.Errorf("WASM serialize execution (%s, code %d): %w", wasmPath, exitCode, err)
	}

	return outBytes, nil
}
