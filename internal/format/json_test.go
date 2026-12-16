package format

import (
	"testing"
)

func TestJSONParseSingleAndArray(t *testing.T) {
	// Cas 1 : Objet JSON unique
	single := []byte(`{"id": 1, "name": "Alice"}`)
	items, err := Parse(".json", single)
	if err != nil {
		t.Fatalf("unique JSON parsing error: %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "Alice" {
		t.Errorf("unexpected result: %+v", items)
	}

	// Cas 2 : Tableau JSON
	list := []byte(`[{"name": "Alice"}, {"name": "Bob"}]`)
	items, err = Parse(".json", list)
	if err != nil {
		t.Fatalf("JSON array parsing error: %v", err)
	}
	if len(items) != 2 || items[1]["name"] != "Bob" {
		t.Errorf("unexpected result: %+v", items)
	}
}

func TestJSONRoundTripAndInvalidSyntax(t *testing.T) {
	raw := []byte(`[{"id": 42, "active": true}]`)
	items, err := Parse(".json", raw)
	if err != nil {
		t.Fatalf("initial Parse failure: %v", err)
	}

	serialized, err := Serialize(".json", items)
	if err != nil {
		t.Fatalf("Serialize failure: %v", err)
	}

	reloaded, err := Parse(".json", serialized)
	if err != nil || len(reloaded) != 1 || reloaded[0]["active"] != true {
		t.Fatalf("JSON round-trip failure: %v, %+v", err, reloaded)
	}

	// Syntaxe cassée
	if _, err := Parse(".json", []byte(`{"id": 1,`)); err == nil {
		t.Error("an error was expected for malformed JSON")
	}
}
