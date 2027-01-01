package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("omit", compileOmit)
}

// compileOmit prépare l'ensemble des clés à exclure et retourne une RowFunc streaming O(1).
func compileOmit(params map[string]any) (RowFunc, error) {
	fields, err := extractStringSlice(params, "fields")
	if err != nil {
		return nil, fmt.Errorf("omit action error: %w", err)
	}

	toRemove := make(map[string]struct{}, len(fields))
	for _, f := range fields {
		toRemove[f] = struct{}{}
	}

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		cleaned := make(store.Item, len(item))
		for k, v := range item {
			if _, skip := toRemove[k]; !skip {
				cleaned[k] = v
			}
		}
		return []store.Item{cleaned}, nil
	}, nil
}
