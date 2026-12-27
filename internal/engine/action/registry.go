package action

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
	"github.com/ysamu-dev/2g2g/v2/internal/wasm"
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
