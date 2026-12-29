package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("pick", compilePick)
}

// compilePick valide la liste des champs à conserver ('fields') et retourne une RowFunc streaming O(1).
func compilePick(params map[string]any) (RowFunc, error) {
	fields, err := extractStringSlice(params, "fields")
	if err != nil {
		return nil, fmt.Errorf("pick action error: %w", err)
	}

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		picked := make(store.Item, len(fields))
		for _, field := range fields {
			if val, exists := item[field]; exists {
				picked[field] = val
			}
		}
		return []store.Item{picked}, nil
	}, nil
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
