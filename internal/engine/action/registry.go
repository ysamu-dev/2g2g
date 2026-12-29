package action

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
	"github.com/ysamu-dev/2g2g/v2/internal/wasm"
)

// Func transforme une collection complète d'items (actions globales : dedup, summarize...).
type Func func(ctx context.Context, items []store.Item, params map[string]any) ([]store.Item, error)

// RowFunc transforme un item unitaire en streaming (retourne 0, 1 ou N items en sortie).
type RowFunc func(ctx context.Context, item store.Item) ([]store.Item, error)

// RowCompiler prépare une action unitaire (ex: compilation unique du bytecode expr) avant le flux streaming.
type RowCompiler func(params map[string]any) (RowFunc, error)

// StreamOptions fournit le contexte mémoire et de troncature aux actions streaming de niveau store.
type StreamOptions struct {
	MaxMemory uint64
	Limit     int // > 0 uniquement si l'action est la dernière étape du pipeline
}

// StreamFunc transforme un store complet vers un store de destination en streaming borné en mémoire.
type StreamFunc func(ctx context.Context, src store.Store, dst store.Store, params map[string]any, opts StreamOptions) error

var (
	registry       = make(map[string]Func)
	rowRegistry    = make(map[string]RowCompiler)
	streamRegistry = make(map[string]StreamFunc)
)

// Register enregistre une action globale (niveau collection).
func Register(name string, fn Func) {
	registry[name] = fn
}

// RegisterRow enregistre une action unitaire streaming et génère automatiquement son wrapper batch.
func RegisterRow(name string, compiler RowCompiler) {
	rowRegistry[name] = compiler

	registry[name] = func(ctx context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
		rowFn, err := compiler(params)
		if err != nil {
			return nil, err
		}
		out := make([]store.Item, 0, len(items))
		for _, item := range items {
			res, err := rowFn(ctx, item)
			if err != nil {
				return nil, err
			}
			out = append(out, res...)
		}
		return out, nil
	}
}

// RegisterStream enregistre une action globale capable de traiter un store en streaming (ex: External Merge Sort).
func RegisterStream(name string, streamFn StreamFunc, batchFallback Func) {
	streamRegistry[name] = streamFn
	registry[name] = batchFallback
}

// CompileRow retourne la fonction unitaire compilée si l'action supporte le streaming O(1).
func CompileRow(name string, params map[string]any) (RowFunc, bool, error) {
	if strings.HasSuffix(name, ".wasm") {
		return nil, false, nil
	}
	compiler, ok := rowRegistry[name]
	if !ok {
		return nil, false, nil
	}
	fn, err := compiler(params)
	return fn, true, err
}

// GetStream retourne la fonction streaming de niveau store si l'action la supporte.
func GetStream(name string) (StreamFunc, bool) {
	if strings.HasSuffix(name, ".wasm") {
		return nil, false
	}
	fn, ok := streamRegistry[name]
	return fn, ok
}

func IsKnown(name string) bool {
	if strings.HasSuffix(name, ".wasm") {
		return true
	}
	_, exists := registry[name]
	return exists
}

// RegisteredNames retourne la liste triée des noms d'actions natives enregistrées.
func RegisteredNames() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func Execute(ctx context.Context, actionName string, items []store.Item, params map[string]any) ([]store.Item, error) {
	if strings.HasSuffix(actionName, ".wasm") {
		return wasm.RunTransform(ctx, actionName, items, params)
	}

	fn, exists := registry[actionName]
	if !exists {
		return nil, fmt.Errorf("unknown action: %s", actionName)
	}

	return fn(ctx, items, params)
}
