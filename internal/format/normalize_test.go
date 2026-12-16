package format

import (
	"testing"
)

func TestNormalizeValidStructures(t *testing.T) {
	// Cas 1 : Objet unique map[string]any
	single := map[string]any{"id": 1, "name": "Alice"}
	items, err := normalize(single)
	if err != nil {
		t.Fatalf("unexpected error for a unique object: %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "Alice" {
		t.Errorf("unexpected result: %+v", items)
	}

	// Cas 2 : Liste d'objets []any
	list := []any{
		map[string]any{"id": 1},
		map[string]any{"id": 2},
	}
	items, err = normalize(list)
	if err != nil {
		t.Fatalf("unexpected error for a list of objects: %v", err)
	}
	if len(items) != 2 || items[1]["id"] != 2 {
		t.Errorf("unexpected result: %+v", items)
	}

	// Cas 3 : Liste vide
	emptyList := []any{}
	items, err = normalize(emptyList)
	if err != nil {
		t.Fatalf("unexpected error for an empty list: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("expected 0 item, got %d", len(items))
	}
}

func TestNormalizeInvalidStructures(t *testing.T) {
	invalidCases := []struct {
		name  string
		input any
	}{
		{
			name:  "primitive value (string)",
			input: "just a string",
		},
		{
			name:  "primitive value (number)",
			input: 42,
		},
		{
			name:  "nil value",
			input: nil,
		},
		{
			name:  "list containing a non-object element",
			input: []any{map[string]any{"id": 1}, "invalid element"},
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := normalize(tc.input); err == nil {
				t.Errorf("an error was expected for the case '%s'", tc.name)
			}
		})
	}
}
