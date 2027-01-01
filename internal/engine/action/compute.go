package action

import (
	"context"
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/expr-lang/expr"
)

func init() {
	RegisterRow("compute", compileCompute)
}

// compileCompute compile l'expression expr une seule fois et retourne une RowFunc streaming.
func compileCompute(params map[string]any) (RowFunc, error) {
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

	index := 0
	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		val, err := expr.Run(program, map[string]any(item))
		if err != nil {
			return nil, fmt.Errorf("compute evaluation error at item %d: %w", index, err)
		}
		index++
		item[field] = val
		return []store.Item{item}, nil
	}, nil
}
