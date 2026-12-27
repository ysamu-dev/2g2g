package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("pick", pickItems)
}

// pickItems ne conserve que la liste des champs demandés ('fields') pour chaque élément.
func pickItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	fields, err := extractStringSlice(params, "fields")
	if err != nil {
		return nil, fmt.Errorf("pick action error: %w", err)
	}

	out := make([]store.Item, len(items))
	for i, item := range items {
		picked := make(store.Item, len(fields))
		for _, field := range fields {
			if val, exists := item[field]; exists {
				picked[field] = val
			}
		}
		out[i] = picked
	}

	return out, nil
}

// extractStringSlice extrait et valide un paramètre de type liste de chaînes non vide.
func extractStringSlice(params map[string]any, key string) ([]string, error) {
	raw, ok := params[key]
	if !ok {
		return nil, fmt.Errorf("missing required '%s' parameter", key)
	}

	var res []string
	switch v := raw.(type) {
	case []string:
		res = v
	case []any:
		for _, elem := range v {
			s, isStr := elem.(string)
			if !isStr || s == "" {
				return nil, fmt.Errorf("'%s' elements must be non-empty strings", key)
			}
			res = append(res, s)
		}
	default:
		return nil, fmt.Errorf("'%s' parameter must be a list of strings", key)
	}

	if len(res) == 0 {
		return nil, fmt.Errorf("'%s' parameter cannot be empty", key)
	}
	return res, nil
}
