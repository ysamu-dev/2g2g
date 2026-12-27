package action

import (
	"context"
	"fmt"
	"maps"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("fill", fillItems)
}

// fillItems remplace les champs absents, nil ou vides ("") par les valeurs par défaut définies dans 'fields'.
func fillItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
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

	out := make([]store.Item, len(items))
	for i, item := range items {
		filled := make(store.Item, len(item)+len(defaults))
		maps.Copy(filled, item)
		for k, defaultVal := range defaults {
			cur, exists := filled[k]
			if !exists || cur == nil || cur == "" {
				filled[k] = defaultVal
			}
		}
		out[i] = filled
	}

	return out, nil
}
