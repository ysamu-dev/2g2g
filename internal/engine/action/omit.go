package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("omit", omitItems)
}

// omitItems supprime la liste des champs spécifiés ('fields') de chaque élément.
func omitItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	fields, err := extractStringSlice(params, "fields")
	if err != nil {
		return nil, fmt.Errorf("omit action error: %w", err)
	}

	toRemove := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		toRemove[f] = struct{}{}
	}

	out := make([]store.Item, len(items))
	for i, item := range items {
		cleaned := make(store.Item, len(item))
		for k, v := range item {
			if _, skip := toRemove[k]; !skip {
				cleaned[k] = v
			}
		}
		out[i] = cleaned
	}

	return out, nil
}
