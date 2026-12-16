package action

import (
	"context"
	"strings"
	"testing"

	"2g2g/internal/store"
)

func TestFilterAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"name": "Alice", "age": 30, "active": true},
		{"name": "Bob", "age": 16, "active": true},
		{"name": "Charlie", "age": 25, "active": false},
		{"name": "Dana"}, // Champs manquants gérés via AllowUndefinedVariables
	}

	t.Run("nominal filtering successful", func(t *testing.T) {
		res, err := Execute(ctx, "filter", items, map[string]any{
			"condition": "age != nil && age >= 18 && active == true",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res) != 1 || res[0]["name"] != "Alice" {
			t.Errorf("expected only Alice, got %+v", res)
		}
	})

	t.Run("missing condition parameter", func(t *testing.T) {
		_, err := Execute(ctx, "filter", items, map[string]any{})
		if err == nil || !strings.Contains(err.Error(), "condition") {
			t.Errorf("expected missing condition error, got %v", err)
		}
	})

	t.Run("invalid expression syntax", func(t *testing.T) {
		_, err := Execute(ctx, "filter", items, map[string]any{
			"condition": "age >=",
		})
		if err == nil || !strings.Contains(err.Error(), "invalid filter condition") {
			t.Errorf("expected compilation error, got %v", err)
		}
	})

	t.Run("non-boolean expression", func(t *testing.T) {
		_, err := Execute(ctx, "filter", items, map[string]any{
			"condition": "name",
		})
		if err == nil || !strings.Contains(err.Error(), "filter evaluation error") {
			t.Errorf("expected boolean cast evaluation error, got %v", err)
		}
	})

	t.Run("runtime error during evaluation", func(t *testing.T) {
		badItems := []store.Item{{"a": "not-a-number"}}
		_, err := Execute(ctx, "filter", badItems, map[string]any{
			"condition": "a > 10",
		})
		if err == nil || !strings.Contains(err.Error(), "filter evaluation error") {
			t.Errorf("expected runtime evaluation error, got %v", err)
		}
	})
}

func TestComputeAction(t *testing.T) {
	ctx := context.Background()

	t.Run("calculation and addition of a field", func(t *testing.T) {
		items := []store.Item{
			{"first_name": "Alice", "last_name": "Smith", "price": 10.0, "qty": 3.0},
			{"first_name": "Bob", "last_name": "Jones", "price": 20.0, "qty": 2.0},
		}

		res, err := Execute(ctx, "compute", items, map[string]any{
			"field":      "summary",
			"expression": "first_name + ' ' + last_name + ': ' + string(price * qty)",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["summary"] != "Alice Smith: 30" {
			t.Errorf("unexpected computed value: %v", res[0]["summary"])
		}
		if res[1]["summary"] != "Bob Jones: 40" {
			t.Errorf("unexpected computed value: %v", res[1]["summary"])
		}
	})

	t.Run("missing field parameter", func(t *testing.T) {
		_, err := Execute(ctx, "compute", nil, map[string]any{
			"expression": "1 + 1",
		})
		if err == nil || !strings.Contains(err.Error(), "field") {
			t.Errorf("expected missing field error, got %v", err)
		}
	})

	t.Run("missing expression parameter", func(t *testing.T) {
		_, err := Execute(ctx, "compute", nil, map[string]any{
			"field": "total",
		})
		if err == nil || !strings.Contains(err.Error(), "expression") {
			t.Errorf("expected missing expression error, got %v", err)
		}
	})

	t.Run("invalid expression syntax", func(t *testing.T) {
		_, err := Execute(ctx, "compute", nil, map[string]any{
			"field":      "total",
			"expression": "1 + * 2",
		})
		if err == nil || !strings.Contains(err.Error(), "invalid compute expression") {
			t.Errorf("expected compilation error, got %v", err)
		}
	})

	t.Run("runtime error during calculation", func(t *testing.T) {
		items := []store.Item{{"x": "text"}}
		_, err := Execute(ctx, "compute", items, map[string]any{
			"field":      "res",
			"expression": "x / 2",
		})
		if err == nil || !strings.Contains(err.Error(), "compute evaluation error") {
			t.Errorf("expected runtime evaluation error, got %v", err)
		}
	})
}
