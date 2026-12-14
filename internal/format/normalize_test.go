package format

import (
	"testing"
)

func TestNormalizeValidStructures(t *testing.T) {
	// Cas 1 : Objet unique map[string]any
	single := map[string]any{"id": 1, "name": "Alice"}
	items, err := normalize(single)
	if err != nil {
		t.Fatalf("erreur inattendue pour un objet unique : %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "Alice" {
		t.Errorf("résultat inattendu : %+v", items)
	}

	// Cas 2 : Liste d'objets []any
	list := []any{
		map[string]any{"id": 1},
		map[string]any{"id": 2},
	}
	items, err = normalize(list)
	if err != nil {
		t.Fatalf("erreur inattendue pour une liste d'objets : %v", err)
	}
	if len(items) != 2 || items[1]["id"] != 2 {
		t.Errorf("résultat inattendu : %+v", items)
	}

	// Cas 3 : Liste vide
	emptyList := []any{}
	items, err = normalize(emptyList)
	if err != nil {
		t.Fatalf("erreur inattendue pour une liste vide : %v", err)
	}
	if len(items) != 0 {
		t.Errorf("attendu 0 item, obtenu %d", len(items))
	}
}

func TestNormalizeInvalidStructures(t *testing.T) {
	invalidCases := []struct {
		name  string
		input any
	}{
		{
			name:  "valeur primitive (string)",
			input: "juste une chaîne",
		},
		{
			name:  "valeur primitive (nombre)",
			input: 42,
		},
		{
			name:  "valeur nil",
			input: nil,
		},
		{
			name:  "liste contenant un élément non-objet",
			input: []any{map[string]any{"id": 1}, "élément invalide"},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := normalize(tc.input); err == nil {
				t.Errorf("une erreur était attendue pour le cas '%s'", tc.name)
			}
		})
	}
}
