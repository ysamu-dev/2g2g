package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/expr-lang/expr"
)

func init() {
	RegisterRow("filter", compileFilter)
}

// compileFilter compile la condition booléenne expr une seule fois et retourne une RowFunc streaming.
func compileFilter(params map[string]any) (RowFunc, error) {
	condition, _ := params["condition"].(string)
	if condition == "" {
		return nil, fmt.Errorf("the 'condition' parameter is required for filter")
	}

	program, err := expr.Compile(condition, expr.AsBool(), expr.AllowUndefinedVariables())
	if err != nil {
		return nil, fmt.Errorf("invalid filter condition %q: %w", condition, err)
	}

	index := 0
	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		out, err := expr.Run(program, map[string]any(item))
		if err != nil {
			return nil, fmt.Errorf("filter evaluation error at item %d: %w", index, err)
		}
		index++

		if out.(bool) {
			return []store.Item{item}, nil
		}
		return nil, nil
	}, nil
}
