package action

import (
	"context"
	"strings"
	"testing"

	"2g2g/internal/store"
)

func TestSortAction(t *testing.T) {
	ctx := context.Background()

	t.Run("sort by field ascending and descending", func(t *testing.T) {
		items := []store.Item{
			{"name": "Charlie"},
			{"name": "Alice"},
			{"name": "Bob"},
		}

		asc, err := Execute(ctx, "sort", items, map[string]any{"field": "name", "order": "asc"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if asc[0]["name"] != "Alice" || asc[1]["name"] != "Bob" || asc[2]["name"] != "Charlie" {
			t.Errorf("unexpected ascending order: %+v", asc)
		}

		desc, err := Execute(ctx, "sort", items, map[string]any{"field": "name", "order": "desc"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if desc[0]["name"] != "Charlie" || desc[1]["name"] != "Bob" || desc[2]["name"] != "Alice" {
			t.Errorf("unexpected descending order: %+v", desc)
		}
	})

	t.Run("numeric comparison on numeric types", func(t *testing.T) {
		items := []store.Item{
			{"id": "hundred", "val": 100},
			{"id": "twenty", "val": int64(20)},
			{"id": "twenty_tie", "val": float32(20.0)},
			{"id": "five", "val": 5.5},
		}

		res, err := Execute(ctx, "sort", items, map[string]any{"field": "val"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["id"] != "five" || res[1]["id"] != "twenty" || res[2]["id"] != "twenty_tie" || res[3]["id"] != "hundred" {
			t.Errorf("expected numeric order (5.5, 20, 20, 100), got: %+v", res)
		}
	})

	t.Run("dynamic sort by expr expression", func(t *testing.T) {
		items := []store.Item{
			{"item": "A", "price": 10.0, "qty": 5.0}, // 50
			{"item": "B", "price": 25.0, "qty": 1.0}, // 25
			{"item": "C", "price": 15.0, "qty": 6.0}, // 90
		}

		res, err := Execute(ctx, "sort", items, map[string]any{
			"expression": "price * qty",
			"order":      "desc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["item"] != "C" || res[1]["item"] != "A" || res[2]["item"] != "B" {
			t.Errorf("expected dynamic sort order C, A, B, got: %+v", res)
		}
	})

	t.Run("validation and runtime errors", func(t *testing.T) {
		errCases := []struct {
			name   string
			items  []store.Item
			params map[string]any
			substr string
		}{
			{
				name:   "missing field and expression",
				items:  nil,
				params: map[string]any{},
				substr: "either 'field' or 'expression'",
			},
			{
				name:   "both field and expression provided",
				items:  nil,
				params: map[string]any{"field": "name", "expression": "name"},
				substr: "mutually exclusive",
			},
			{
				name:   "invalid order parameter",
				items:  nil,
				params: map[string]any{"field": "name", "order": "random"},
				substr: "invalid 'order' parameter",
			},
			{
				name:   "invalid expr syntax",
				items:  nil,
				params: map[string]any{"expression": "price *"},
				substr: "invalid sort expression",
			},
			{
				name:   "runtime evaluation error",
				items:  []store.Item{{"x": "not-a-number"}},
				params: map[string]any{"expression": "x / 2"},
				substr: "sort evaluation error",
			},
		}

		for _, tc := range errCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := Execute(ctx, "sort", tc.items, tc.params)
				if err == nil || !strings.Contains(err.Error(), tc.substr) {
					t.Errorf("expected error containing %q, got %v", tc.substr, err)
				}
			})
		}
	})
}
