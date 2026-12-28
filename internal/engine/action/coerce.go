package action

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("coerce", compileCoerce)
}

// compileCoerce valide le mapping champ -> type cible ("int", "float", "bool", "string") une seule fois
// et retourne une RowFunc exécutable en streaming O(1).
func compileCoerce(params map[string]any) (RowFunc, error) {
	rawFields, ok := params["fields"].(map[string]any)
	if !ok || len(rawFields) == 0 {
		return nil, fmt.Errorf("the 'fields' parameter is required for coerce")
	}

	targets := make(map[string]string, len(rawFields))
	for field, rawType := range rawFields {
		targetType, ok := rawType.(string)
		if !ok || targetType == "" {
			return nil, fmt.Errorf("coerce action error: field '%s': target type must be a non-empty string", field)
		}
		switch targetType {
		case "int", "float", "bool", "string":
			targets[field] = targetType
		default:
			return nil, fmt.Errorf("coerce action error: field '%s': unsupported target type %q", field, targetType)
		}
	}

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		for field, targetType := range targets {
			val, exists := item[field]
			if !exists || val == nil {
				continue
			}

			// Ignore les chaînes vides pour les types non-string (fréquent dans les CSV)
			if s, isStr := val.(string); isStr && s == "" && targetType != "string" {
				continue
			}

			converted, err := coerceValue(val, targetType)
			if err != nil {
				return nil, fmt.Errorf("coerce action error: field '%s': %w", field, err)
			}
			item[field] = converted
		}

		return []store.Item{item}, nil
	}, nil
}

// coerceValue convertit une valeur unitaire non nulle vers le type cible demandé.
func coerceValue(val any, targetType string) (any, error) {
	switch targetType {
	case "string":
		return fmt.Sprintf("%v", val), nil

	case "int":
		switch v := val.(type) {
		case int:
			return int64(v), nil
		case int64:
			return v, nil
		case float64:
			if math.Trunc(v) != v {
				return nil, fmt.Errorf("cannot convert %v to int", val)
			}
			return int64(v), nil
		case bool:
			if v {
				return int64(1), nil
			}
			return int64(0), nil
		case string:
			parsed, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
			if err != nil {
				return nil, fmt.Errorf("cannot convert %q to int", v)
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("cannot convert %v to int", val)
		}

	case "float":
		switch v := val.(type) {
		case float64:
			return v, nil
		case int:
			return float64(v), nil
		case int64:
			return float64(v), nil
		case bool:
			if v {
				return 1.0, nil
			}
			return 0.0, nil
		case string:
			normalized := strings.ReplaceAll(strings.TrimSpace(v), ",", ".")
			parsed, err := strconv.ParseFloat(normalized, 64)
			if err != nil {
				return nil, fmt.Errorf("cannot convert %q to float", v)
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("cannot convert %v to float", val)
		}

	default: // "bool"
		switch v := val.(type) {
		case bool:
			return v, nil
		case int:
			return v != 0, nil
		case int64:
			return v != 0, nil
		case float64:
			return v != 0, nil
		case string:
			trimmed := strings.TrimSpace(v)
			switch strings.ToLower(trimmed) {
			case "yes":
				return true, nil
			case "no":
				return false, nil
			}
			parsed, err := strconv.ParseBool(trimmed)
			if err != nil {
				return nil, fmt.Errorf("cannot convert %q to bool", v)
			}
			return parsed, nil
		default:
			return nil, fmt.Errorf("cannot convert %v to bool", val)
		}
	}
}
