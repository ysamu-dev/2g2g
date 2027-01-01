package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestCoerceSuccess(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{
			"age_str":      " 42 ",
			"age_float":    30.0,
			"age_int":      25,
			"age_int64":    int64(99),
			"age_bool_t":   true,
			"age_bool_f":   false,
			"price_str":    "19,99",
			"price_int":    10,
			"price_int64":  int64(20),
			"price_float":  5.5,
			"price_bool_t": true,
			"price_bool_f": false,
			"flag_str_t":   "true",
			"flag_yes":     "YES",
			"flag_no":      "No",
			"flag_bool":    true,
			"flag_int":     1,
			"flag_int64":   int64(0),
			"flag_float":   2.5,
			"zip_int":      75001,
			"zip_bool":     true,
		},
	}

	params := map[string]any{
		"fields": map[string]any{
			"age_str":      "int",
			"age_float":    "int",
			"age_int":      "int",
			"age_int64":    "int",
			"age_bool_t":   "int",
			"age_bool_f":   "int",
			"price_str":    "float",
			"price_int":    "float",
			"price_int64":  "float",
			"price_float":  "float",
			"price_bool_t": "float",
			"price_bool_f": "float",
			"flag_str_t":   "bool",
			"flag_yes":     "bool",
			"flag_no":      "bool",
			"flag_bool":    "bool",
			"flag_int":     "bool",
			"flag_int64":   "bool",
			"flag_float":   "bool",
			"zip_int":      "string",
			"zip_bool":     "string",
		},
	}

	res, err := Execute(ctx, "coerce", items, params)
	if err != nil {
		t.Fatalf("unexpected coerce error: %v", err)
	}

	got := res[0]

	// Vérification des conversions vers int64
	if got["age_str"] != int64(42) || got["age_float"] != int64(30) || got["age_int"] != int64(25) ||
		got["age_int64"] != int64(99) || got["age_bool_t"] != int64(1) || got["age_bool_f"] != int64(0) {
		t.Errorf("unexpected int coercions: %+v", got)
	}

	// Vérification des conversions vers float64
	if got["price_str"] != 19.99 || got["price_int"] != 10.0 || got["price_int64"] != 20.0 ||
		got["price_float"] != 5.5 || got["price_bool_t"] != 1.0 || got["price_bool_f"] != 0.0 {
		t.Errorf("unexpected float coercions: %+v", got)
	}

	// Vérification des conversions vers bool
	if got["flag_str_t"] != true || got["flag_yes"] != true || got["flag_no"] != false ||
		got["flag_bool"] != true || got["flag_int"] != true || got["flag_int64"] != false || got["flag_float"] != true {
		t.Errorf("unexpected bool coercions: %+v", got)
	}

	// Vérification des conversions vers string
	if got["zip_int"] != "75001" || got["zip_bool"] != "true" {
		t.Errorf("unexpected string coercions: %+v", got)
	}
}

func TestCoerceEdgeCasesIgnored(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{
			"null_field":  nil,
			"empty_int":   "",
			"empty_float": "",
			"empty_bool":  "",
			"empty_str":   "",
		},
	}

	params := map[string]any{
		"fields": map[string]any{
			"missing_field": "int",
			"null_field":    "float",
			"empty_int":     "int",
			"empty_float":   "float",
			"empty_bool":    "bool",
			"empty_str":     "string",
		},
	}

	res, err := Execute(ctx, "coerce", items, params)
	if err != nil {
		t.Fatalf("unexpected error on edge cases: %v", err)
	}

	got := res[0]
	if _, exists := got["missing_field"]; exists {
		t.Error("missing field should not be created")
	}
	if got["null_field"] != nil {
		t.Errorf("nil field should remain nil, got: %v", got["null_field"])
	}
	if got["empty_int"] != "" || got["empty_float"] != "" || got["empty_bool"] != "" || got["empty_str"] != "" {
		t.Errorf("empty strings should remain unchanged, got: %+v", got)
	}
}

func TestCoerceErrors(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		items     []store.Item
		params    map[string]any
		wantInErr string
	}{
		{
			name:      "missing fields parameter",
			items:     []store.Item{{"a": 1}},
			params:    map[string]any{},
			wantInErr: "'fields' parameter is required",
		},
		{
			name:      "empty fields map",
			items:     []store.Item{{"a": 1}},
			params:    map[string]any{"fields": map[string]any{}},
			wantInErr: "'fields' parameter is required",
		},
		{
			name:      "non-string target type",
			items:     []store.Item{{"a": 1}},
			params:    map[string]any{"fields": map[string]any{"a": 123}},
			wantInErr: "target type must be a non-empty string",
		},
		{
			name:      "unsupported target type",
			items:     []store.Item{{"a": 1}},
			params:    map[string]any{"fields": map[string]any{"a": "date"}},
			wantInErr: "unsupported target type",
		},
		{
			name:      "invalid string to int",
			items:     []store.Item{{"age": "abc"}},
			params:    map[string]any{"fields": map[string]any{"age": "int"}},
			wantInErr: `cannot convert "abc" to int`,
		},
		{
			name:      "non-integer float to int",
			items:     []store.Item{{"age": 42.5}},
			params:    map[string]any{"fields": map[string]any{"age": "int"}},
			wantInErr: "cannot convert 42.5 to int",
		},
		{
			name:      "unsupported type to int",
			items:     []store.Item{{"age": []int{1, 2}}},
			params:    map[string]any{"fields": map[string]any{"age": "int"}},
			wantInErr: "to int",
		},
		{
			name:      "invalid string to float",
			items:     []store.Item{{"price": "not-a-float"}},
			params:    map[string]any{"fields": map[string]any{"price": "float"}},
			wantInErr: `cannot convert "not-a-float" to float`,
		},
		{
			name:      "unsupported type to float",
			items:     []store.Item{{"price": map[string]any{"x": 1}}},
			params:    map[string]any{"fields": map[string]any{"price": "float"}},
			wantInErr: "to float",
		},
		{
			name:      "invalid string to bool",
			items:     []store.Item{{"active": "maybe"}},
			params:    map[string]any{"fields": map[string]any{"active": "bool"}},
			wantInErr: `cannot convert "maybe" to bool`,
		},
		{
			name:      "unsupported type to bool",
			items:     []store.Item{{"active": []string{"a"}}},
			params:    map[string]any{"fields": map[string]any{"active": "bool"}},
			wantInErr: "to bool",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Execute(ctx, "coerce", tc.items, tc.params)
			if err == nil || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("expected error containing %q, got: %v", tc.wantInErr, err)
			}
		})
	}
}
