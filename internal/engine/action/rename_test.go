package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestRenameAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"first_name": "Alice", "last_name": "Smith", "age": 30},
	}

	t.Run("renames keys using map[string]any", func(t *testing.T) {
		res, err := Execute(ctx, "rename", items, map[string]any{
			"mapping": map[string]any{
				"first_name": "prenom",
				"last_name":  "nom",
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["prenom"] != "Alice" || res[0]["nom"] != "Smith" || res[0]["age"] != 30 {
			t.Errorf("unexpected renamed item: %+v", res[0])
		}
		if _, oldExists := res[0]["first_name"]; oldExists {
			t.Error("old key 'first_name' should not exist")
		}
	})

	t.Run("accepts map[string]string directly", func(t *testing.T) {
		res, err := Execute(ctx, "rename", items, map[string]any{
			"mapping": map[string]string{"age": "years"},
		})
		if err != nil || res[0]["years"] != 30 {
			t.Fatalf("unexpected result with map[string]string: err=%v res=%+v", err, res)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		errCases := []map[string]any{
			{},
			{"mapping": "invalid"},
			{"mapping": map[string]string{}},
			{"mapping": map[string]string{"": "dest"}},
			{"mapping": map[string]any{"src": 123}},
			{"mapping": map[string]any{"src": ""}},
		}
		for _, params := range errCases {
			if _, err := Execute(ctx, "rename", items, params); err == nil || !strings.Contains(err.Error(), "rename action error") {
				t.Errorf("expected rename validation error for %+v, got: %v", params, err)
			}
		}
	})
}
