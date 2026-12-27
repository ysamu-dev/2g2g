package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestOmitAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"id": 1, "name": "Alice", "_temp": "x", "password": "secret"},
	}

	t.Run("removes specified fields", func(t *testing.T) {
		res, err := Execute(ctx, "omit", items, map[string]any{
			"fields": []any{"_temp", "password"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res[0]) != 2 || res[0]["id"] != 1 || res[0]["name"] != "Alice" {
			t.Errorf("unexpected item after omit: %+v", res[0])
		}
	})

	t.Run("validation error when fields missing", func(t *testing.T) {
		if _, err := Execute(ctx, "omit", items, map[string]any{}); err == nil || !strings.Contains(err.Error(), "omit action error") {
			t.Errorf("expected omit validation error, got: %v", err)
		}
	})
}
