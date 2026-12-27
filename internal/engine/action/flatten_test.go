package action

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestFlattenDefaultAndSeparator(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{
			"id": 1,
			"user": map[string]any{
				"name": "Alice",
				"address": store.Item{
					"city": "Paris",
					"zip":  "75001",
				},
			},
			"tags":  []string{"admin", "dev"},
			"empty": map[string]any{},
			"notes": nil,
		},
	}

	// 1. Aplatissement par défaut (séparateur ".")
	resDefault, err := Execute(ctx, "flatten", items, nil)
	if err != nil {
		t.Fatalf("unexpected flatten error: %v", err)
	}

	expectedDefault := store.Item{
		"id":                1,
		"user.name":         "Alice",
		"user.address.city": "Paris",
		"user.address.zip":  "75001",
		"tags":              []string{"admin", "dev"},
		"empty":             map[string]any{},
		"notes":             nil,
	}
	if !reflect.DeepEqual(resDefault[0], expectedDefault) {
		t.Errorf("default flatten mismatch:\ngot:  %+v\nwant: %+v", resDefault[0], expectedDefault)
	}

	// 2. Aplatissement avec séparateur personnalisé "_"
	itemsSep := []store.Item{
		{
			"meta": map[string]any{
				"source": map[string]any{"env": "prod"},
			},
		},
	}
	resSep, err := Execute(ctx, "flatten", itemsSep, map[string]any{"separator": "_"})
	if err != nil {
		t.Fatalf("unexpected flatten error with custom separator: %v", err)
	}
	if resSep[0]["meta_source_env"] != "prod" {
		t.Errorf("expected 'meta_source_env' = 'prod', got: %+v", resSep[0])
	}
}

func TestFlattenFieldsAndMaxDepth(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{
			"user": map[string]any{
				"name": "Bob",
				"address": map[string]any{
					"city": "Lyon",
				},
			},
			"meta": map[string]any{
				"role": "editor",
			},
		},
	}

	// 1. Ciblage via 'fields' ([]string) + 'max_depth' (int)
	res, err := Execute(ctx, "flatten", items, map[string]any{
		"fields":    []string{"user"},
		"max_depth": 1,
	})
	if err != nil {
		t.Fatalf("unexpected flatten error: %v", err)
	}

	got := res[0]
	if got["user.name"] != "Bob" {
		t.Errorf("expected 'user.name' = 'Bob', got: %+v", got)
	}
	addr, ok := got["user.address"].(map[string]any)
	if !ok || addr["city"] != "Lyon" {
		t.Errorf("expected 'user.address' to remain nested at max_depth=1, got: %+v", got)
	}
	meta, ok := got["meta"].(map[string]any)
	if !ok || meta["role"] != "editor" {
		t.Errorf("expected 'meta' to remain untouched when excluded from fields, got: %+v", got)
	}

	// 2. Ciblage via 'fields' ([]any) + 'max_depth' (float64 issu de JSON)
	itemsJSON := []store.Item{
		{
			"a": map[string]any{"b": map[string]any{"c": 42}},
		},
	}
	resJSON, err := Execute(ctx, "flatten", itemsJSON, map[string]any{
		"fields":    []any{"a"},
		"max_depth": float64(2),
	})
	if err != nil {
		t.Fatalf("unexpected flatten error with []any/float64: %v", err)
	}
	if resJSON[0]["a.b.c"] != 42 {
		t.Errorf("expected 'a.b.c' = 42, got: %+v", resJSON[0])
	}
}

func TestFlattenErrors(t *testing.T) {
	ctx := context.Background()
	sample := []store.Item{{"a": map[string]any{"b": 1}}}

	tests := []struct {
		name      string
		params    map[string]any
		wantInErr string
	}{
		{
			name:      "empty separator",
			params:    map[string]any{"separator": ""},
			wantInErr: "'separator' must be a non-empty string",
		},
		{
			name:      "non-string separator",
			params:    map[string]any{"separator": 123},
			wantInErr: "'separator' must be a non-empty string",
		},
		{
			name:      "non-integer max_depth",
			params:    map[string]any{"max_depth": "two"},
			wantInErr: "'max_depth' must be a positive integer",
		},
		{
			name:      "zero max_depth",
			params:    map[string]any{"max_depth": 0},
			wantInErr: "'max_depth' must be >= 1",
		},
		{
			name:      "invalid fields type",
			params:    map[string]any{"fields": "user"},
			wantInErr: "'fields' must be a non-empty list of strings",
		},
		{
			name:      "empty fields slice",
			params:    map[string]any{"fields": []string{}},
			wantInErr: "'fields' must be a non-empty list of strings",
		},
		{
			name:      "empty string inside []string fields",
			params:    map[string]any{"fields": []string{""}},
			wantInErr: "'fields' must be a non-empty list of strings",
		},
		{
			name:      "non-string inside []any fields",
			params:    map[string]any{"fields": []any{42}},
			wantInErr: "'fields' must be a non-empty list of strings",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Execute(ctx, "flatten", sample, tc.params)
			if err == nil || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("expected error containing %q, got: %v", tc.wantInErr, err)
			}
		})
	}
}
