package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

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
