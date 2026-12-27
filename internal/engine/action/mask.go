package action

import (
	"context"
	"fmt"
	"maps"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("mask", maskItems)
}

// maskItems masque les valeurs des champs spécifiés ('fields') par remplacement fixe ou partiel ('keep_last').
func maskItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	fields, err := extractStringSlice(params, "fields")
	if err != nil {
		return nil, fmt.Errorf("mask action error: %w", err)
	}

	replacement := "***"
	if rawRep, exists := params["replacement"]; exists {
		repStr, ok := rawRep.(string)
		if !ok {
			return nil, fmt.Errorf("mask action error: 'replacement' parameter must be a string")
		}
		replacement = repStr
	}

	keepLast := 0
	if rawKeep, exists := params["keep_last"]; exists {
		val, ok := parseNonNegativeInt(rawKeep)
		if !ok {
			return nil, fmt.Errorf("mask action error: 'keep_last' parameter must be a non-negative integer")
		}
		keepLast = val
	}

	out := make([]store.Item, len(items))
	for i, item := range items {
		masked := maps.Clone(item)
		if masked == nil {
			masked = make(store.Item)
		}

		for _, field := range fields {
			val, exists := masked[field]
			if !exists || val == nil {
				continue
			}

			if keepLast > 0 {
				strVal := fmt.Sprintf("%v", val)
				runes := []rune(strVal)
				if len(runes) <= keepLast {
					masked[field] = strings.Repeat("*", len(runes))
				} else {
					masked[field] = strings.Repeat("*", len(runes)-keepLast) + string(runes[len(runes)-keepLast:])
				}
			} else {
				masked[field] = replacement
			}
		}

		out[i] = masked
	}

	return out, nil
}

// parseNonNegativeInt convertit un entier (int, int64, float64 issu de JSON/YAML) en int >= 0.
func parseNonNegativeInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, n >= 0
	case int64:
		return int(n), n >= 0
	case float64:
		if n < 0 || n != float64(int(n)) {
			return 0, false
		}
		return int(n), true
	default:
		return 0, false
	}
}
