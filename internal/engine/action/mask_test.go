package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestMaskAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"name": "Alice", "email": "alice@example.com", "card": "4111222233334444", "pin": "12", "empty": nil},
		nil,
	}

	t.Run("full replacement with default and custom string", func(t *testing.T) {
		resDefault, err := Execute(ctx, "mask", items, map[string]any{
			"fields": []string{"email", "empty", "missing"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resDefault[0]["email"] != "***" || resDefault[0]["empty"] != nil || resDefault[0]["name"] != "Alice" {
			t.Errorf("unexpected default masked item: %+v", resDefault[0])
		}

		resCustom, err := Execute(ctx, "mask", items, map[string]any{
			"fields":      []any{"email"},
			"replacement": "[REDACTED]",
		})
		if err != nil || resCustom[0]["email"] != "[REDACTED]" {
			t.Fatalf("unexpected custom masked item: err=%v item=%+v", err, resCustom[0])
		}
	})

	t.Run("partial masking with keep_last", func(t *testing.T) {
		res, err := Execute(ctx, "mask", items, map[string]any{
			"fields":    []string{"card", "pin"},
			"keep_last": 4,
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["card"] != "************4444" {
			t.Errorf("expected '************4444', got %v", res[0]["card"])
		}
		// Lorsque la longueur <= keep_last, toute la valeur est masquée par des '*'
		if res[0]["pin"] != "**" {
			t.Errorf("expected '**', got %v", res[0]["pin"])
		}

		// Accepte aussi int64 et float64 (issus de JSON/YAML)
		for _, numVal := range []any{int64(2), float64(2)} {
			r, err := Execute(ctx, "mask", items, map[string]any{
				"fields":    []string{"card"},
				"keep_last": numVal,
			})
			if err != nil || !strings.HasSuffix(r[0]["card"].(string), "44") {
				t.Fatalf("unexpected result for keep_last=%T(%v): err=%v res=%+v", numVal, numVal, err, r)
			}
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		errCases := []map[string]any{
			{},
			{"fields": []string{"email"}, "replacement": 123},
			{"fields": []string{"email"}, "keep_last": -1},
			{"fields": []string{"email"}, "keep_last": 2.5},
			{"fields": []string{"email"}, "keep_last": "4"},
		}
		for _, params := range errCases {
			if _, err := Execute(ctx, "mask", items, params); err == nil || !strings.Contains(err.Error(), "mask action error") {
				t.Errorf("expected mask validation error for %+v, got: %v", params, err)
			}
		}
	})
}
