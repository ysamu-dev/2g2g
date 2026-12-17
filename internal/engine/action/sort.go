package action

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"2g2g/internal/store"

	"github.com/expr-lang/expr"
)

func init() {
	Register("sort", sortItems)
}

type indexedItem struct {
	item store.Item
	key  any
}

// sortItems trie les éléments selon un champ ('field') ou une expression dynamique ('expression').
func sortItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	field, _ := params["field"].(string)
	expression, _ := params["expression"].(string)
	order, _ := params["order"].(string)

	if field == "" && expression == "" {
		return nil, fmt.Errorf("either 'field' or 'expression' parameter is required for sort")
	}
	if field != "" && expression != "" {
		return nil, fmt.Errorf("'field' and 'expression' parameters are mutually exclusive for sort")
	}

	if order != "" && strings.ToLower(order) != "asc" && strings.ToLower(order) != "desc" {
		return nil, fmt.Errorf("invalid 'order' parameter %q for sort: must be 'asc' or 'desc'", order)
	}
	desc := strings.ToLower(order) == "desc"

	indexed := make([]indexedItem, len(items))

	if expression != "" {
		program, err := expr.Compile(expression, expr.AllowUndefinedVariables())
		if err != nil {
			return nil, fmt.Errorf("invalid sort expression %q: %w", expression, err)
		}

		for i, item := range items {
			val, err := expr.Run(program, map[string]any(item))
			if err != nil {
				return nil, fmt.Errorf("sort evaluation error at item %d: %w", i, err)
			}
			indexed[i] = indexedItem{item: item, key: val}
		}
	} else {
		for i, item := range items {
			indexed[i] = indexedItem{item: item, key: item[field]}
		}
	}

	sort.SliceStable(indexed, func(i, j int) bool {
		cmp := compareSortKeys(indexed[i].key, indexed[j].key)
		if desc {
			return cmp > 0
		}
		return cmp < 0
	})

	for i, entry := range indexed {
		items[i] = entry.item
	}

	return items, nil
}

// compareSortKeys compare deux clés de tri numériquement si possible, sinon lexicographiquement.
func compareSortKeys(a, b any) int {
	numA, okA := toFloat64(a)
	numB, okB := toFloat64(b)
	if okA && okB {
		if numA < numB {
			return -1
		}
		if numA > numB {
			return 1
		}
		return 0
	}

	strA := fmt.Sprintf("%v", a)
	strB := fmt.Sprintf("%v", b)
	return strings.Compare(strA, strB)
}

// toFloat64 convertit les types numériques Go courants en float64.
func toFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	case float64:
		return n, true
	case float32:
		return float64(n), true
	default:
		return 0, false
	}
}
