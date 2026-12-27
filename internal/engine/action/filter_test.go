package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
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
