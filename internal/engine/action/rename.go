package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("rename", compileRename)
}

// compileRename valide la table de correspondance 'mapping' (ancien -> nouveau) et retourne une RowFunc streaming O(1).
func compileRename(params map[string]any) (RowFunc, error) {
	mapping, err := extractStringMap(params, "mapping")
	if err != nil {
		return nil, fmt.Errorf("rename action error: %w", err)
	}

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		renamed := make(store.Item, len(item))
		for k, v := range item {
			if newKey, found := mapping[k]; found {
				renamed[newKey] = v
			} else {
				renamed[k] = v
			}
		}
		return []store.Item{renamed}, nil
	}, nil
}

// extractStringMap extrait et valide une map[string]string non vide depuis les paramètres.
func extractStringMap(params map[string]any, key string) (map[string]string, error) {
	raw, ok := params[key]
	if !ok {
		return nil, fmt.Errorf("missing required '%s' parameter", key)
	}

	res := make(map[string]string)
	switch v := raw.(type) {
	case map[string]string:
		for k, val := range v {
			if k == "" || val == "" {
				return nil, fmt.Errorf("'%s' keys and values must be non-empty strings", key)
			}
			res[k] = val
		}
	case map[string]any:
		for k, elem := range v {
			s, isStr := elem.(string)
			if k == "" || !isStr || s == "" {
				return nil, fmt.Errorf("'%s' keys and values must be non-empty strings", key)
			}
			res[k] = s
		}
	default:
		return nil, fmt.Errorf("'%s' parameter must be a key-value map", key)
	}

	if len(res) == 0 {
		return nil, fmt.Errorf("'%s' parameter cannot be empty", key)
	}
	return res, nil
}
