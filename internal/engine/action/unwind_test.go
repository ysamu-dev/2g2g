package action

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestUnwindSuccess(t *testing.T) {
	ctx := context.Background()

	t.Run("unwinds slice in-place and preserves empty, nil, or missing fields", func(t *testing.T) {
		items := []store.Item{
			{"id": 1, "name": "Alice", "tags": []any{"admin", "dev"}},
			{"id": 2, "name": "Bob", "tags": []string{"ops"}},
			{"id": 3, "name": "Empty", "tags": []any{}},
			{"id": 4, "name": "Charlie", "tags": nil},
			{"id": 5, "name": "Diana"},
		}

		res, err := Execute(ctx, "unwind", items, map[string]any{"field": "tags"})
		if err != nil {
			t.Fatalf("unexpected unwind error: %v", err)
		}

		expected := []store.Item{
			{"id": 1, "name": "Alice", "tags": "admin"},
			{"id": 1, "name": "Alice", "tags": "dev"},
			{"id": 2, "name": "Bob", "tags": "ops"},
			{"id": 3, "name": "Empty", "tags": nil},
			{"id": 4, "name": "Charlie", "tags": nil},
			{"id": 5, "name": "Diana", "tags": nil},
		}
		if !reflect.DeepEqual(res, expected) {
			t.Errorf("unwind mismatch:\ngot:  %+v\nwant: %+v", res, expected)
		}

		// Vérifie l'isolation des clones générés
		res[0]["name"] = "Mutated"
		if res[1]["name"] != "Alice" {
			t.Error("unwound items should be independent shallow clones")
		}
	})

	t.Run("unwinds into target field using 'as' and removes source field", func(t *testing.T) {
		items := []store.Item{
			{"id": 1, "scores": []int{10, 20}},
			{"id": 2, "scores": []int{}},
		}

		res, err := Execute(ctx, "unwind", items, map[string]any{
			"field": "scores",
			"as":    "score",
		})
		if err != nil {
			t.Fatalf("unexpected unwind error with 'as': %v", err)
		}

		expected := []store.Item{
			{"id": 1, "score": 10},
			{"id": 1, "score": 20},
			{"id": 2, "score": nil},
		}
		if !reflect.DeepEqual(res, expected) {
			t.Errorf("unwind with 'as' mismatch:\ngot:  %+v\nwant: %+v", res, expected)
		}
	})
}

func TestUnwindErrors(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		items     []store.Item
		params    map[string]any
		wantInErr string
	}{
		{
			name:      "missing field parameter",
			items:     []store.Item{{"tags": []string{"a"}}},
			params:    map[string]any{},
			wantInErr: "'field' parameter is required",
		},
		{
			name:      "invalid 'as' parameter type",
			items:     []store.Item{{"tags": []string{"a"}}},
			params:    map[string]any{"field": "tags", "as": 123},
			wantInErr: "'as' must be a non-empty string",
		},
		{
			name:      "empty 'as' parameter",
			items:     []store.Item{{"tags": []string{"a"}}},
			params:    map[string]any{"field": "tags", "as": ""},
			wantInErr: "'as' must be a non-empty string",
		},
		{
			name:      "target field is not a list",
			items:     []store.Item{{"tags": "not-a-list"}},
			params:    map[string]any{"field": "tags"},
			wantInErr: "field 'tags' is not a list",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Execute(ctx, "unwind", tc.items, tc.params)
			if err == nil || !strings.Contains(err.Error(), tc.wantInErr) {
				t.Errorf("expected error containing %q, got: %v", tc.wantInErr, err)
			}
		})
	}
}
