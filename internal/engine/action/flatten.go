package action

import (
	"context"
	"fmt"
	"slices"
	"sort"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("flatten", compileFlatten)
}

// compileFlatten valide les options d'aplatissement une seule fois et retourne une RowFunc streaming O(1).
func compileFlatten(params map[string]any) (RowFunc, error) {
	separator := "."
	if rawSep, exists := params["separator"]; exists {
		sep, ok := rawSep.(string)
		if !ok || sep == "" {
			return nil, fmt.Errorf("flatten action error: 'separator' must be a non-empty string")
		}
		separator = sep
	}

	maxDepth := 0
	if rawDepth, exists := params["max_depth"]; exists {
		switch d := rawDepth.(type) {
		case int:
			maxDepth = d
		case float64:
			maxDepth = int(d)
		default:
			return nil, fmt.Errorf("flatten action error: 'max_depth' must be a positive integer")
		}
		if maxDepth < 1 {
			return nil, fmt.Errorf("flatten action error: 'max_depth' must be >= 1")
		}
	}

	var targetSet map[string]bool
	if rawFields, exists := params["fields"]; exists {
		fields, err := parseStringList(rawFields)
		if err != nil || len(fields) == 0 {
			return nil, fmt.Errorf("flatten action error: 'fields' must be a non-empty list of strings")
		}
		targetSet = make(map[string]bool, len(fields))
		for _, f := range fields {
			targetSet[f] = true
		}
	}

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		flat := make(store.Item, len(item))
		for _, k := range sortedKeys(item) {
			v := item[k]
			if targetSet != nil && !targetSet[k] {
				flat[k] = v
				continue
			}
			flattenEntry(flat, k, v, separator, 0, maxDepth)
		}
		return []store.Item{flat}, nil
	}, nil
}

// flattenEntry déplie récursivement une entrée si sa valeur est un objet non vide et que maxDepth n'est pas atteint.
func flattenEntry(dst store.Item, prefix string, val any, sep string, depth, maxDepth int) {
	subMap, isObj := asMap(val)
	if !isObj || len(subMap) == 0 || (maxDepth > 0 && depth >= maxDepth) {
		dst[prefix] = val
		return
	}

	for _, k := range sortedKeys(subMap) {
		flattenEntry(dst, prefix+sep+k, subMap[k], sep, depth+1, maxDepth)
	}
}

// asMap normalise les sous-objets issus des différents décodeurs (JSON/YAML/store.Item).
func asMap(val any) (map[string]any, bool) {
	switch m := val.(type) {
	case map[string]any:
		return m, true
	case store.Item:
		return map[string]any(m), true
	default:
		return nil, false
	}
}

// sortedKeys retourne les clés triées d'une map pour garantir un parcours déterministe.
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// parseStringList extrait une liste de chaînes non vides depuis []string ou []any.
func parseStringList(raw any) ([]string, error) {
	switch list := raw.(type) {
	case []string:
		if slices.Contains(list, "") {
			return nil, fmt.Errorf("empty string")
		}
		return list, nil
	case []any:
		out := make([]string, 0, len(list))
		for _, elem := range list {
			s, ok := elem.(string)
			if !ok || s == "" {
				return nil, fmt.Errorf("non-string or empty element")
			}
			out = append(out, s)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("not a list")
	}
}
