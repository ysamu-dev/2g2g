package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/expr-lang/expr"
)

func init() {
	Register("compute", computeItems)
}

// computeItems évalue une expression dynamique sur chaque élément et affecte le résultat à 'field'.
func computeItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("the 'field' parameter is required for compute")
	}

	expression, _ := params["expression"].(string)
	if expression == "" {
		return nil, fmt.Errorf("the 'expression' parameter is required for compute")
	}

	program, err := expr.Compile(expression, expr.AllowUndefinedVariables())
	if err != nil {
		return nil, fmt.Errorf("invalid compute expression %q: %w", expression, err)
	}

	for i, item := range items {
		val, err := expr.Run(program, map[string]any(item))
		if err != nil {
			return nil, fmt.Errorf("compute evaluation error at item %d: %w", i, err)
		}
		item[field] = val
	}

	return items, nil
}
