package action

import (
	"context"
	"fmt"
	"strings"

	"2g2g/internal/store"
	"2g2g/internal/wasm"
)

type Func func(ctx context.Context, items []store.Item, params map[string]any) ([]store.Item, error)

var registry = make(map[string]Func)

func Register(name string, fn Func) {
	registry[name] = fn
}

func IsKnown(name string) bool {
	if strings.HasSuffix(name, ".wasm") {
		return true
	}
	_, exists := registry[name]
	return exists
}

func Execute(ctx context.Context, actionName string, items []store.Item, params map[string]any) ([]store.Item, error) {
	if strings.HasSuffix(actionName, ".wasm") {
		return wasm.RunTransform(ctx, actionName, items, params)
	}

	fn, exists := registry[actionName]
	if !exists {
		return nil, fmt.Errorf("action inconnue: %s", actionName)
	}

	return fn(ctx, items, params)
}
