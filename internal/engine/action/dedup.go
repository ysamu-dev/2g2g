package action

import (
	"context"
	"fmt"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("dedup", dedupItems)
}

// dedupItems supprime les éléments en double selon un champ ('field') ou une liste de champs ('fields').
func dedupItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	keys, err := extractDedupFields(params)
	if err != nil {
		return nil, err
	}

	keep, _ := params["keep"].(string)
	if keep == "" {
		keep = "first"
	}
	keep = strings.ToLower(keep)
	if keep != "first" && keep != "last" {
		return nil, fmt.Errorf("invalid 'keep' strategy %q for dedup: must be 'first' or 'last'", keep)
	}

	seen := make(map[string]int, len(items))
	result := make([]store.Item, 0, len(items))

	for _, item := range items {
		compositeKey := buildCompositeKey(item, keys)

		if idx, exists := seen[compositeKey]; exists {
			if keep == "last" {
				result[idx] = item
			}
			continue
		}

		seen[compositeKey] = len(result)
		result = append(result, item)
	}

	return result, nil
}

// extractDedupFields extrait la liste des champs clés depuis 'field' (string) ou 'fields' ([]string / []any).
func extractDedupFields(params map[string]any) ([]string, error) {
	if rawFields, ok := params["fields"]; ok && rawFields != nil {
		switch v := rawFields.(type) {
		case []string:
			if len(v) == 0 {
				return nil, fmt.Errorf("the 'fields' parameter cannot be empty for dedup")
			}
			return v, nil
		case []any:
			if len(v) == 0 {
				return nil, fmt.Errorf("the 'fields' parameter cannot be empty for dedup")
			}
			fields := make([]string, 0, len(v))
			for _, elem := range v {
				s, ok := elem.(string)
				if !ok || s == "" {
					return nil, fmt.Errorf("all entries in 'fields' must be non-empty strings")
				}
				fields = append(fields, s)
			}
			return fields, nil
		default:
			return nil, fmt.Errorf("the 'fields' parameter must be a list of strings")
		}
	}

	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("either 'field' or 'fields' parameter is required for dedup")
	}
	return []string{field}, nil
}

// buildCompositeKey construit une clé déterministe sans collision à partir des valeurs des champs ciblés.
func buildCompositeKey(item store.Item, keys []string) string {
	var b strings.Builder
	for _, k := range keys {
		val, exists := item[k]
		if !exists {
			b.WriteString("<missing>\x00")
			continue
		}
		fmt.Fprintf(&b, "%T:%v\x00", val, val)
	}
	return b.String()
}
