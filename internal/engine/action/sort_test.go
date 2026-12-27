package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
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

	t.Run("multi-column sort with 'by'", func(t *testing.T) {
		items := []store.Item{
			{"name": "Alice", "age": 25, "id": 1},
			{"name": "Bob", "age": 30, "id": 2},
			{"name": "Alice", "age": 40, "id": 3},
			{"name": "Alice", "age": 25, "id": 4}, // Égalité parfaite avec id=1 sur name et age
		}

		// Tri par name ascendant (défaut), puis age descendant
		res, err := Execute(ctx, "sort", items, map[string]any{
			"by": []any{"name", "age:desc"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["id"] != 3 || res[1]["id"] != 1 || res[2]["id"] != 4 || res[3]["id"] != 2 {
			t.Errorf("unexpected multi-column order: %+v", res)
		}

		// Vérifie aussi avec []string direct et :asc explicite
		res2, err := Execute(ctx, "sort", items, map[string]any{
			"by": []string{"name:asc", "age:asc"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res2[0]["id"] != 1 || res2[1]["id"] != 4 || res2[2]["id"] != 3 {
			t.Errorf("unexpected []string multi-column order: %+v", res2)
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

		resDesc, err := Execute(ctx, "sort", items, map[string]any{
			"expression": "price * qty",
			"order":      "desc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resDesc[0]["item"] != "C" || resDesc[1]["item"] != "A" || resDesc[2]["item"] != "B" {
			t.Errorf("expected dynamic descending order C, A, B, got: %+v", resDesc)
		}

		resAsc, err := Execute(ctx, "sort", items, map[string]any{
			"expression": "price * qty",
			"order":      "asc",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resAsc[0]["item"] != "B" || resAsc[1]["item"] != "A" || resAsc[2]["item"] != "C" {
			t.Errorf("expected dynamic ascending order B, A, C, got: %+v", resAsc)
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
				name:   "missing field, expression and by",
				items:  nil,
				params: map[string]any{},
				substr: "one of 'field', 'expression', or 'by'",
			},
			{
				name:   "mutually exclusive parameters",
				items:  nil,
				params: map[string]any{"field": "name", "by": []string{"name:asc"}},
				substr: "mutually exclusive",
			},
			{
				name:   "invalid order parameter",
				items:  nil,
				params: map[string]any{"field": "name", "order": "random"},
				substr: "invalid 'order' parameter",
			},
			{
				name:   "invalid by type",
				items:  nil,
				params: map[string]any{"by": "name:asc"},
				substr: "expected a list of strings",
			},
			{
				name:   "invalid by element type",
				items:  nil,
				params: map[string]any{"by": []any{123}},
				substr: "expected string",
			},
			{
				name:   "empty by slice",
				items:  nil,
				params: map[string]any{"by": []string{}},
				substr: "cannot be empty",
			},
			{
				name:   "malformed by criterion",
				items:  nil,
				params: map[string]any{"by": []string{"name:asc:extra"}},
				substr: "invalid sort criterion",
			},
			{
				name:   "invalid by direction",
				items:  nil,
				params: map[string]any{"by": []string{"name:sideways"}},
				substr: "invalid sort direction",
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
