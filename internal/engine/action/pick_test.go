package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestPickAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"id": 1, "name": "Alice", "email": "alice@example.com", "secret": "xyz"},
		{"id": 2, "name": "Bob"},
	}

	t.Run("keeps only specified fields", func(t *testing.T) {
		res, err := Execute(ctx, "pick", items, map[string]any{
			"fields": []any{"id", "email"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res[0]) != 2 || res[0]["id"] != 1 || res[0]["email"] != "alice@example.com" {
			t.Errorf("unexpected picked item[0]: %+v", res[0])
		}
		if _, hasSecret := res[0]["secret"]; hasSecret {
			t.Error("secret field should have been removed")
		}
		if len(res[1]) != 1 || res[1]["id"] != 2 {
			t.Errorf("unexpected picked item[1]: %+v", res[1])
		}
	})

	t.Run("accepts []string directly", func(t *testing.T) {
		res, err := Execute(ctx, "pick", items, map[string]any{
			"fields": []string{"name"},
		})
		if err != nil || len(res[0]) != 1 || res[0]["name"] != "Alice" {
			t.Fatalf("unexpected result with []string: err=%v res=%+v", err, res)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		errCases := []map[string]any{
			{},
			{"fields": "name"},
			{"fields": []string{}},
			{"fields": []any{123}},
			{"fields": []any{""}},
		}
		for _, params := range errCases {
			if _, err := Execute(ctx, "pick", items, params); err == nil || !strings.Contains(err.Error(), "pick action error") {
				t.Errorf("expected pick validation error for %+v, got: %v", params, err)
			}
		}
	})
}
