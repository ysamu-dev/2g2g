package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestFillAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"name": "Alice", "role": nil, "country": ""},
		{"name": "Bob", "role": "admin", "country": "BE"},
	}

	t.Run("fills missing, nil, and empty string fields without overwriting valid values", func(t *testing.T) {
		res, err := Execute(ctx, "fill", items, map[string]any{
			"fields": map[string]any{
				"role":    "guest",
				"country": "FR",
				"active":  true,
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["role"] != "guest" || res[0]["country"] != "FR" || res[0]["active"] != true {
			t.Errorf("unexpected filled item[0]: %+v", res[0])
		}
		if res[1]["role"] != "admin" || res[1]["country"] != "BE" || res[1]["active"] != true {
			t.Errorf("existing values in item[1] should be preserved: %+v", res[1])
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		errCases := []map[string]any{
			{},
			{"fields": "not-a-map"},
			{"fields": map[string]any{}},
		}
		for _, params := range errCases {
			if _, err := Execute(ctx, "fill", items, params); err == nil || !strings.Contains(err.Error(), "fill action error") {
				t.Errorf("expected fill validation error for %+v, got: %v", params, err)
			}
		}
	})
}
