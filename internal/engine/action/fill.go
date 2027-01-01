package action

import (
	"context"
	"fmt"
	"maps"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("fill", compileFill)
}

// compileFill valide la map de valeurs par défaut 'fields' et retourne une RowFunc streaming O(1).
func compileFill(params map[string]any) (RowFunc, error) {
	rawFields, ok := params["fields"]
	if !ok {
		return nil, fmt.Errorf("fill action error: missing required 'fields' parameter")
	}

	defaults, isMap := rawFields.(map[string]any)
	if !isMap {
		return nil, fmt.Errorf("fill action error: 'fields' parameter must be a key-value map")
	}
	if len(defaults) == 0 {
		return nil, fmt.Errorf("fill action error: 'fields' parameter cannot be empty")
	}

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		filled := make(store.Item, len(item)+len(defaults))
		maps.Copy(filled, item)
		for k, defaultVal := range defaults {
			cur, exists := filled[k]
			if !exists || cur == nil || cur == "" {
				filled[k] = defaultVal
			}
		}
		return []store.Item{filled}, nil
	}, nil
}
