package action

import (
	"context"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestHashAction(t *testing.T) {
	ctx := context.Background()

	items := []store.Item{
		{"name": "Alice", "email": "alice@example.com", "empty": nil},
		nil,
	}

	t.Run("hashes fields with default sha256", func(t *testing.T) {
		res, err := Execute(ctx, "hash", items, map[string]any{
			"fields": []string{"email", "empty", "missing"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// SHA-256 de "alice@example.com" = ff8d9819fc0e12bf0d24892e45987e249a28dce836a85cad60e28eaaa8c6d976
		expected := "ff8d9819fc0e12bf0d24892e45987e249a28dce836a85cad60e28eaaa8c6d976"
		if res[0]["email"] != expected {
			t.Errorf("expected sha256 %q, got %v", expected, res[0]["email"])
		}
		if res[0]["empty"] != nil || res[0]["name"] != "Alice" {
			t.Errorf("non-targeted or nil fields should remain untouched: %+v", res[0])
		}
	})

	t.Run("supports sha512, sha1, and salt", func(t *testing.T) {
		res512, err := Execute(ctx, "hash", items, map[string]any{
			"fields":    []any{"email"},
			"algorithm": "SHA512",
			"salt":      "my-secret-salt",
		})
		if err != nil {
			t.Fatalf("unexpected error with sha512+salt: %v", err)
		}
		digest512, ok := res512[0]["email"].(string)
		if !ok || len(digest512) != 128 {
			t.Errorf("expected 128-char hex sha512 digest, got %v", res512[0]["email"])
		}

		res1, err := Execute(ctx, "hash", items, map[string]any{
			"fields":    []string{"email"},
			"algorithm": "sha1",
		})
		if err != nil {
			t.Fatalf("unexpected error with sha1: %v", err)
		}
		digest1, ok := res1[0]["email"].(string)
		if !ok || len(digest1) != 40 {
			t.Errorf("expected 40-char hex sha1 digest, got %v", res1[0]["email"])
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		errCases := []map[string]any{
			{},
			{"fields": []string{"email"}, "algorithm": 123},
			{"fields": []string{"email"}, "algorithm": ""},
			{"fields": []string{"email"}, "algorithm": "md4"},
			{"fields": []string{"email"}, "salt": 456},
		}
		for _, params := range errCases {
			if _, err := Execute(ctx, "hash", items, params); err == nil || !strings.Contains(err.Error(), "hash action error") {
				t.Errorf("expected hash validation error for %+v, got: %v", params, err)
			}
		}
	})
}
