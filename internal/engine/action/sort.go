package action

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/expr-lang/expr"
)

func init() {
	Register("sort", sortItems)
}

type sortCriterion struct {
	field string
	desc  bool
}

type indexedItem struct {
	item store.Item
	keys []any
}

// sortItems trie les éléments selon un champ ('field'), une expression ('expression') ou une liste multi-critères ('by').
func sortItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	field, _ := params["field"].(string)
	expression, _ := params["expression"].(string)
	rawBy, hasBy := params["by"]
	order, _ := params["order"].(string)

	// Vérification qu'un seul mode de tri est fourni
	modes := 0
	if field != "" {
		modes++
	}
	if expression != "" {
		modes++
	}
	if hasBy {
		modes++
	}

	if modes == 0 {
		return nil, fmt.Errorf("one of 'field', 'expression', or 'by' parameter is required for sort")
	}
	if modes > 1 {
		return nil, fmt.Errorf("'field', 'expression', and 'by' parameters are mutually exclusive for sort")
	}

	if order != "" && strings.ToLower(order) != "asc" && strings.ToLower(order) != "desc" {
		return nil, fmt.Errorf("invalid 'order' parameter %q for sort: must be 'asc' or 'desc'", order)
	}
	defaultDesc := strings.ToLower(order) == "desc"

	indexed := make([]indexedItem, len(items))

	if hasBy {
		criteria, err := parseSortBy(rawBy)
		if err != nil {
			return nil, err
		}
		for i, item := range items {
			keys := make([]any, len(criteria))
			for k, c := range criteria {
				keys[k] = item[c.field]
			}
			indexed[i] = indexedItem{item: item, keys: keys}
		}

		sort.SliceStable(indexed, func(i, j int) bool {
			for k, c := range criteria {
				cmp := compareSortKeys(indexed[i].keys[k], indexed[j].keys[k])
				if cmp == 0 {
					continue
				}
				if c.desc {
					return cmp > 0
				}
				return cmp < 0
			}
			return false
		})
	} else if expression != "" {
		program, err := expr.Compile(expression, expr.AllowUndefinedVariables())
		if err != nil {
			return nil, fmt.Errorf("invalid sort expression %q: %w", expression, err)
		}

		for i, item := range items {
			val, err := expr.Run(program, map[string]any(item))
			if err != nil {
				return nil, fmt.Errorf("sort evaluation error at item %d: %w", i, err)
			}
			indexed[i] = indexedItem{item: item, keys: []any{val}}
		}

		sort.SliceStable(indexed, func(i, j int) bool {
			cmp := compareSortKeys(indexed[i].keys[0], indexed[j].keys[0])
			if defaultDesc {
				return cmp > 0
			}
			return cmp < 0
		})
	} else {
		for i, item := range items {
			indexed[i] = indexedItem{item: item, keys: []any{item[field]}}
		}

		sort.SliceStable(indexed, func(i, j int) bool {
			cmp := compareSortKeys(indexed[i].keys[0], indexed[j].keys[0])
			if defaultDesc {
				return cmp > 0
			}
			return cmp < 0
		})
	}

	for i, entry := range indexed {
		items[i] = entry.item
	}

	return items, nil
}

// parseSortBy décode une liste de spécifications "champ" ou "champ:asc|desc".
func parseSortBy(raw any) ([]sortCriterion, error) {
	var specs []string
	switch v := raw.(type) {
	case []string:
		specs = v
	case []any:
		for _, elem := range v {
			s, ok := elem.(string)
			if !ok {
				return nil, fmt.Errorf("invalid 'by' element in sort: expected string")
			}
			specs = append(specs, s)
		}
	default:
		return nil, fmt.Errorf("invalid 'by' parameter in sort: expected a list of strings")
	}

	if len(specs) == 0 {
		return nil, fmt.Errorf("'by' parameter in sort cannot be empty")
	}

	criteria := make([]sortCriterion, 0, len(specs))
	for _, spec := range specs {
		parts := strings.Split(spec, ":")
		if len(parts) > 2 || strings.TrimSpace(parts[0]) == "" {
			return nil, fmt.Errorf("invalid sort criterion %q: expected 'field' or 'field:asc|desc'", spec)
		}

		fieldName := strings.TrimSpace(parts[0])
		desc := false
		if len(parts) == 2 {
			dir := strings.ToLower(strings.TrimSpace(parts[1]))
			switch dir {
			case "asc":
				desc = false
			case "desc":
				desc = true
			default:
				return nil, fmt.Errorf("invalid sort direction %q in %q: must be 'asc' or 'desc'", parts[1], spec)
			}
		}
		criteria = append(criteria, sortCriterion{field: fieldName, desc: desc})
	}

	return criteria, nil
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
