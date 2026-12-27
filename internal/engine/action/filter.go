package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/expr-lang/expr"
)

func init() {
	Register("filter", filterItems)
}

// filterItems filtre la collection en ne conservant que les éléments dont la condition s'évalue à true.
func filterItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	condition, _ := params["condition"].(string)
	if condition == "" {
		return nil, fmt.Errorf("the 'condition' parameter is required for filter")
	}

	program, err := expr.Compile(condition, expr.AsBool(), expr.AllowUndefinedVariables())
	if err != nil {
		return nil, fmt.Errorf("invalid filter condition %q: %w", condition, err)
	}

	filtered := make([]store.Item, 0, len(items))
	for i, item := range items {
		out, err := expr.Run(program, map[string]any(item))
		if err != nil {
			return nil, fmt.Errorf("filter evaluation error at item %d: %w", i, err)
		}

		if out.(bool) {
			filtered = append(filtered, item)
		}
	}

	return filtered, nil
}
