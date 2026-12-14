package action

import (
	"context"
	"testing"

	"2g2g/internal/store"
)

func TestSortActionAscAndDesc(t *testing.T) {
	ctx := context.Background()

	// Tri ascendant
	ascItems := []store.Item{
		{"name": "Charlie"},
		{"name": "Alice"},
		{"name": "Bob"},
	}
	asc, err := Execute(ctx, "sort", ascItems, map[string]any{
		"field": "name",
		"order": "asc",
	})
	if err != nil {
		t.Fatalf("erreur sort asc : %v", err)
	}
	if asc[0]["name"] != "Alice" || asc[1]["name"] != "Bob" || asc[2]["name"] != "Charlie" {
		t.Errorf("tri ascendant incorrect : %+v", asc)
	}

	// Tri descendant (insensible à la casse sur "DESC")
	descItems := []store.Item{
		{"name": "Alice"},
		{"name": "Charlie"},
		{"name": "Bob"},
	}
	desc, err := Execute(ctx, "sort", descItems, map[string]any{
		"field": "name",
		"order": "DESC",
	})
	if err != nil {
		t.Fatalf("erreur sort desc : %v", err)
	}
	if desc[0]["name"] != "Charlie" || desc[1]["name"] != "Bob" || desc[2]["name"] != "Alice" {
		t.Errorf("tri descendant incorrect : %+v", desc)
	}
}

func TestSortActionMissingFieldError(t *testing.T) {
	ctx := context.Background()
	items := []store.Item{{"name": "Alice"}}

	if _, err := Execute(ctx, "sort", items, map[string]any{}); err == nil {
		t.Error("une erreur était attendue lorsque le paramètre 'field' est manquant")
	}
}
