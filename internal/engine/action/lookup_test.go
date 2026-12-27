package action

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestLookupAction(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()

	clientsCSV := filepath.Join(tmpDir, "clients.csv")
	_ = os.WriteFile(clientsCSV, []byte("id,name,country\n1,Alice,FR\n2,Bob,BE\n"), 0o644)

	vatJSON := filepath.Join(tmpDir, "vat.json")
	_ = os.WriteFile(vatJSON, []byte(`[{"country": "FR", "rate": 20.0}, {"country": "BE", "rate": 21.0}]`), 0o644)

	orders := []store.Item{
		{"order_id": "A1", "client_id": "1", "total": 100},
		{"order_id": "A2", "client_id": "2", "total": 200},
		{"order_id": "A3", "client_id": "999", "total": 50}, // Client inconnu
		nil, // Élément nil toléré
	}

	t.Run("nested enrichment with 'as' and chained nested lookup", func(t *testing.T) {
		// 1. Jointure commandes -> clients sous la clé 'client'
		step1, err := Execute(ctx, "lookup", orders, map[string]any{
			"from": clientsCSV,
			"on":   "client_id=id",
			"as":   "client",
		})
		if err != nil {
			t.Fatalf("unexpected error on step1: %v", err)
		}

		client1, ok := step1[0]["client"].(store.Item)
		if !ok || client1["name"] != "Alice" {
			t.Fatalf("expected nested client Alice on order A1, got: %+v", step1[0])
		}
		if _, hasClient := step1[2]["client"]; hasClient {
			t.Error("unknown client 999 should not attach a client object")
		}

		// 2. Deuxième jointure chaînée sur le champ imbriqué 'client.country'
		step2, err := Execute(ctx, "lookup", step1, map[string]any{
			"from": vatJSON,
			"on":   "client.country=country",
			"as":   "vat",
		})
		if err != nil {
			t.Fatalf("unexpected error on step2: %v", err)
		}

		vat2, ok := step2[1]["vat"].(store.Item)
		if !ok || vat2["rate"] != 21.0 {
			t.Fatalf("expected nested VAT 21.0 for Bob (BE), got: %+v", step2[1])
		}
	})

	t.Run("nested path missing key or non-object intermediate value", func(t *testing.T) {
		itemsWithNested := []store.Item{
			{"client": store.Item{"name": "Alice"}},
		}

		// Clé absente dans un store.Item imbriqué (couvre case store.Item -> !ok)
		res1, err := Execute(ctx, "lookup", itemsWithNested, map[string]any{
			"from": vatJSON,
			"on":   "client.missing_country=country",
			"as":   "vat",
		})
		if err != nil || res1[0]["vat"] != nil {
			t.Fatalf("expected no match on missing nested key, got err=%v res=%+v", err, res1)
		}

		// Segment intermédiaire scalaire (couvre default dans getNestedValue)
		res2, err := Execute(ctx, "lookup", itemsWithNested, map[string]any{
			"from": vatJSON,
			"on":   "client.name.sub=country",
			"as":   "vat",
		})
		if err != nil || res2[0]["vat"] != nil {
			t.Fatalf("expected no match when traversing scalar field, got err=%v res=%+v", err, res2)
		}
	})

	t.Run("flat merge when 'as' is omitted and single field 'on'", func(t *testing.T) {
		items := []store.Item{
			{"country": "FR", "label": "ExistingLabel"},
		}
		res, err := Execute(ctx, "lookup", items, map[string]any{
			"from": vatJSON,
			"on":   "country", // Identique des deux côtés
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res[0]["rate"] != 20.0 || res[0]["label"] != "ExistingLabel" {
			t.Errorf("unexpected flat-merged item: %+v", res[0])
		}
	})

	t.Run("ignores reference items missing foreign key", func(t *testing.T) {
		partialRef := filepath.Join(tmpDir, "partial.json")
		_ = os.WriteFile(partialRef, []byte(`[{"other": "x"}, {"id": "1", "tag": "vip"}]`), 0o644)

		res, err := Execute(ctx, "lookup", []store.Item{{"id": "1"}}, map[string]any{
			"from": partialRef,
			"on":   "id",
		})
		if err != nil || res[0]["tag"] != "vip" {
			t.Fatalf("expected match on valid ref entry, got err=%v res=%+v", err, res)
		}
	})

	t.Run("validation and file errors", func(t *testing.T) {
		badFormat := filepath.Join(tmpDir, "bad.unknown")
		_ = os.WriteFile(badFormat, []byte("data"), 0o644)

		subDir := filepath.Join(tmpDir, "dir_as_file")
		_ = os.Mkdir(subDir, 0o755)

		errCases := []struct {
			name   string
			params map[string]any
		}{
			{"missing from", map[string]any{"on": "id"}},
			{"missing on", map[string]any{"from": clientsCSV}},
			{"too many equals in on", map[string]any{"from": clientsCSV, "on": "a=b=c"}},
			{"empty local field in on", map[string]any{"from": clientsCSV, "on": "=id"}},
			{"empty foreign field in on", map[string]any{"from": clientsCSV, "on": "id="}},
			{"invalid glob in from", map[string]any{"from": "[unclosed", "on": "id"}},
			{"reference file not found", map[string]any{"from": filepath.Join(tmpDir, "missing.csv"), "on": "id"}},
			{"unreadable directory in from", map[string]any{"from": subDir, "on": "id"}},
			{"unsupported format in from", map[string]any{"from": badFormat, "on": "id"}},
		}

		for _, tc := range errCases {
			t.Run(tc.name, func(t *testing.T) {
				_, err := Execute(ctx, "lookup", orders, tc.params)
				if err == nil || !strings.Contains(err.Error(), "lookup action error") {
					t.Errorf("expected lookup error for %s, got: %v", tc.name, err)
				}
			})
		}
	})
}
