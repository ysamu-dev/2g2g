package action

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	Register("summarize", summarizeItems)
}

type aggSpec struct {
	outField string
	fn       string // "count", "sum", "avg", "min", "max"
	srcField string // vide uniquement pour count()
}

type groupBucket struct {
	keyValues map[string]any
	rows      []store.Item
}

// summarizeItems regroupe les éléments selon 'by' et calcule les agrégations définies dans 'aggregations'.
func summarizeItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	rawAggs, ok := params["aggregations"].(map[string]any)
	if !ok || len(rawAggs) == 0 {
		return nil, fmt.Errorf("the 'aggregations' parameter is required for summarize")
	}

	var byFields []string
	if rawBy, exists := params["by"]; exists {
		switch b := rawBy.(type) {
		case string:
			if b == "" {
				return nil, fmt.Errorf("summarize action error: 'by' must not be empty")
			}
			byFields = []string{b}
		default:
			parsed, err := parseStringList(rawBy)
			if err != nil || len(parsed) == 0 {
				return nil, fmt.Errorf("summarize action error: 'by' must be a non-empty string or list of strings")
			}
			byFields = parsed
		}
	}

	specs, err := parseAggSpecs(rawAggs)
	if err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return []store.Item{}, nil
	}

	// Regroupement en conservant l'ordre d'apparition
	buckets := make(map[string]*groupBucket)
	order := make([]string, 0)

	for _, item := range items {
		groupKey := buildGroupKey(item, byFields)
		bucket, exists := buckets[groupKey]
		if !exists {
			kv := make(map[string]any, len(byFields))
			for _, f := range byFields {
				kv[f] = item[f]
			}
			bucket = &groupBucket{keyValues: kv}
			buckets[groupKey] = bucket
			order = append(order, groupKey)
		}
		bucket.rows = append(bucket.rows, item)
	}

	out := make([]store.Item, 0, len(order))
	for _, groupKey := range order {
		bucket := buckets[groupKey]
		row := make(store.Item, len(byFields)+len(specs))
		for k, v := range bucket.keyValues {
			row[k] = v
		}
		for _, spec := range specs {
			val, err := computeAgg(spec, bucket.rows)
			if err != nil {
				return nil, err
			}
			row[spec.outField] = val
		}
		out = append(out, row)
	}

	return out, nil
}

// parseAggSpecs valide et compile les expressions d'agrégation triées par nom de champ de sortie.
func parseAggSpecs(rawAggs map[string]any) ([]aggSpec, error) {
	outFields := sortedKeys(rawAggs)
	specs := make([]aggSpec, 0, len(outFields))

	for _, outField := range outFields {
		exprStr, ok := rawAggs[outField].(string)
		if !ok || exprStr == "" {
			return nil, fmt.Errorf("summarize action error: aggregation '%s' must be a non-empty string", outField)
		}

		openIdx := strings.IndexByte(exprStr, '(')
		if openIdx <= 0 || !strings.HasSuffix(exprStr, ")") {
			return nil, fmt.Errorf("summarize action error: invalid aggregation syntax %q for '%s'", exprStr, outField)
		}

		fn := strings.TrimSpace(exprStr[:openIdx])
		arg := strings.TrimSpace(exprStr[openIdx+1 : len(exprStr)-1])

		switch fn {
		case "count":
			specs = append(specs, aggSpec{outField: outField, fn: fn, srcField: arg})
		case "sum", "avg", "min", "max":
			if arg == "" {
				return nil, fmt.Errorf("summarize action error: '%s()' requires a source field for '%s'", fn, outField)
			}
			specs = append(specs, aggSpec{outField: outField, fn: fn, srcField: arg})
		default:
			return nil, fmt.Errorf("summarize action error: unsupported aggregation function %q", fn)
		}
	}

	return specs, nil
}

// buildGroupKey génère une clé unique sans collision pour les colonnes de regroupement.
func buildGroupKey(item store.Item, byFields []string) string {
	if len(byFields) == 0 {
		return ""
	}
	var b strings.Builder
	for i, f := range byFields {
		if i > 0 {
			b.WriteByte('\x00')
		}
		val, exists := item[f]
		if !exists || val == nil {
			b.WriteString("<nil>")
			continue
		}
		fmt.Fprintf(&b, "%T:%v", val, val)
	}
	return b.String()
}

// computeAgg calcule la métrique demandée sur l'ensemble des lignes d'un groupe.
func computeAgg(spec aggSpec, rows []store.Item) (any, error) {
	if spec.fn == "count" {
		if spec.srcField == "" {
			return int64(len(rows)), nil
		}
		var count int64
		for _, r := range rows {
			if v, ok := r[spec.srcField]; ok && v != nil {
				count++
			}
		}
		return count, nil
	}

	var (
		sum      float64
		count    int
		minVal   float64
		maxVal   float64
		hasValue bool
	)

	for _, r := range rows {
		raw, ok := r[spec.srcField]
		if !ok || raw == nil {
			continue
		}
		num, err := parseAggFloat(raw)
		if err != nil {
			return nil, fmt.Errorf("summarize action error: field '%s': %w", spec.srcField, err)
		}

		if !hasValue {
			minVal = num
			maxVal = num
			hasValue = true
		} else {
			if num < minVal {
				minVal = num
			}
			if num > maxVal {
				maxVal = num
			}
		}
		sum += num
		count++
	}

	switch spec.fn {
	case "sum":
		return sum, nil
	case "avg":
		if !hasValue {
			return nil, nil
		}
		return sum / float64(count), nil
	case "min":
		if !hasValue {
			return nil, nil
		}
		return minVal, nil
	default: // "max"
		if !hasValue {
			return nil, nil
		}
		return maxVal, nil
	}
}

// parseAggFloat convertit une valeur numérique en float64 pour les calculs d'agrégation.
func parseAggFloat(val any) (float64, error) {
	switch v := val.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil {
			return 0, fmt.Errorf("cannot aggregate non-numeric value %q", v)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("cannot aggregate non-numeric value %v", val)
	}
}
