package action

import (
	"context"
	"fmt"
	"maps"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("unwind", unwindItems)
}

// unwindItems déplie un champ tableau en une ligne distincte par élément tout en préservant les entrées vides ou nulles.
func unwindItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	field, _ := params["field"].(string)
	if field == "" {
		return nil, fmt.Errorf("the 'field' parameter is required for unwind")
	}

	targetField := field
	if rawAs, exists := params["as"]; exists {
		as, ok := rawAs.(string)
		if !ok || as == "" {
			return nil, fmt.Errorf("unwind action error: 'as' must be a non-empty string")
		}
		targetField = as
	}

	out := make([]store.Item, 0, len(items))
	for _, item := range items {
		rawVal, exists := item[field]
		if !exists || rawVal == nil {
			cloned := cloneWithoutKey(item, field)
			cloned[targetField] = nil
			out = append(out, cloned)
			continue
		}

		elems, ok := toAnySlice(rawVal)
		if !ok {
			return nil, fmt.Errorf("unwind action error: field '%s' is not a list", field)
		}

		if len(elems) == 0 {
			cloned := cloneWithoutKey(item, field)
			cloned[targetField] = nil
			out = append(out, cloned)
			continue
		}

		for _, elem := range elems {
			cloned := cloneWithoutKey(item, field)
			cloned[targetField] = elem
			out = append(out, cloned)
		}
	}

	return out, nil
}

// toAnySlice convertit les slices courantes (issues des codecs ou de expr) en []any sans réflexion.
func toAnySlice(val any) ([]any, bool) {
	switch s := val.(type) {
	case []any:
		return s, true
	case []string:
		out := make([]any, len(s))
		for i, v := range s {
			out[i] = v
		}
		return out, true
	case []int:
		out := make([]any, len(s))
		for i, v := range s {
			out[i] = v
		}
		return out, true
	default:
		return nil, false
	}
}

// cloneWithoutKey effectue une copie superficielle de l'élément en retirant la clé source si renommée.
func cloneWithoutKey(src store.Item, removeKey string) store.Item {
	dst := make(store.Item, len(src))
	maps.Copy(dst, src)
	delete(dst, removeKey)
	return dst
}
