package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("rename", renameItems)
}

// renameItems renomme les clés d'un élément selon la table de correspondance 'mapping' (ancien -> nouveau).
func renameItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	mapping, err := extractStringMap(params, "mapping")
	if err != nil {
		return nil, fmt.Errorf("rename action error: %w", err)
	}

	out := make([]store.Item, len(items))
	for i, item := range items {
		renamed := make(store.Item, len(item))
		for k, v := range item {
			if newKey, found := mapping[k]; found {
				renamed[newKey] = v
			} else {
				renamed[k] = v
			}
		}
		out[i] = renamed
	}

	return out, nil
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
