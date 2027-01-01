package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestDedupAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"id": 1, "email": "alice@example.com", "role": "user"},
		{"id": 2, "email": "bob@example.com", "role": "user"},
		{"id": 3, "email": "alice@example.com", "role": "admin"},
		{"id": 4}, // Champ 'email' manquant
		{"id": 5}, // Deuxième élément sans 'email'
	}

	t.Run("dedup by single field keeping first by default", func(t *testing.T) {
		res, err := Execute(ctx, "dedup", items, map[string]any{
			"field": "email",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res) != 3 {
			t.Fatalf("expected 3 items, got %d: %+v", len(res), res)
		}
		if res[0]["id"] != 1 || res[0]["role"] != "user" {
			t.Errorf("expected first Alice (id=1), got %+v", res[0])
		}
		if res[1]["id"] != 2 {
			t.Errorf("expected Bob (id=2), got %+v", res[1])
		}
		if res[2]["id"] != 4 {
			t.Errorf("expected first item with missing email (id=4), got %+v", res[2])
		}
	})

	t.Run("dedup by single field keeping last", func(t *testing.T) {
		res, err := Execute(ctx, "dedup", items, map[string]any{
			"field": "email",
			"keep":  "last",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(res) != 3 {
			t.Fatalf("expected 3 items, got %d", len(res))
		}
		if res[0]["id"] != 3 || res[0]["role"] != "admin" {
			t.Errorf("expected last Alice (id=3), got %+v", res[0])
		}
		if res[2]["id"] != 5 {
			t.Errorf("expected last item with missing email (id=5), got %+v", res[2])
		}
	})

	t.Run("dedup by composite fields ([]string and []any)", func(t *testing.T) {
		compositeItems := []store.Item{
			{"tenant": "t1", "user": "u1", "v": 1},
			{"tenant": "t1", "user": "u2", "v": 2},
			{"tenant": "t1", "user": "u1", "v": 3},
		}

		// Cas []string
		resStr, err := Execute(ctx, "dedup", compositeItems, map[string]any{
			"fields": []string{"tenant", "user"},
		})
		if err != nil || len(resStr) != 2 || resStr[0]["v"] != 1 {
			t.Fatalf("unexpected result for []string fields: err=%v, res=%+v", err, resStr)
		}

		// Cas []any (tel que décodé par yaml.v3)
		resAny, err := Execute(ctx, "dedup", compositeItems, map[string]any{
			"fields": []any{"tenant", "user"},
			"keep":   "last",
		})
		if err != nil || len(resAny) != 2 || resAny[0]["v"] != 3 {
			t.Fatalf("unexpected result for []any fields: err=%v, res=%+v", err, resAny)
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		errCases := []struct {
			name   string
			params map[string]any
			substr string
		}{
			{
				name:   "missing field and fields",
				params: map[string]any{},
				substr: "either 'field' or 'fields'",
			},
			{
				name:   "empty fields []string",
				params: map[string]any{"fields": []string{}},
				substr: "cannot be empty",
			},
			{
				name:   "empty fields []any",
				params: map[string]any{"fields": []any{}},
				substr: "cannot be empty",
			},
			{
				name:   "non-string element in fields",
				params: map[string]any{"fields": []any{"ok", 123}},
				substr: "non-empty strings",
			},
			{
				name:   "invalid type for fields",
				params: map[string]any{"fields": 42},
				substr: "must be a list of strings",
			},
			{
				name:   "invalid keep strategy",
				params: map[string]any{"field": "email", "keep": "middle"},
				substr: "invalid 'keep' strategy",
			},
		}

		for _, tc := range errCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := Execute(ctx, "dedup", items, tc.params)
				if err == nil || !strings.Contains(err.Error(), tc.substr) {
					t.Errorf("expected error containing %q, got %v", tc.substr, err)
				}
			})
		}
	})
}
