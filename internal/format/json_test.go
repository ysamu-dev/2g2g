package format

import (
	"testing"
)

func TestJSONParseSingleAndArray(t *testing.T) {
	// Cas 1 : Objet JSON unique
	single := []byte(`{"id": 1, "name": "Alice"}`)
	items, err := Parse(".json", single)
	if err != nil {
		t.Fatalf("erreur parsing JSON unique : %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "Alice" {
		t.Errorf("résultat inattendu : %+v", items)
	}

	// Cas 2 : Tableau JSON
	list := []byte(`[{"name": "Alice"}, {"name": "Bob"}]`)
	items, err = Parse(".json", list)
	if err != nil {
		t.Fatalf("erreur parsing tableau JSON : %v", err)
	}
	if len(items) != 2 || items[1]["name"] != "Bob" {
		t.Errorf("résultat inattendu : %+v", items)
	}
}

func TestJSONRoundTripAndInvalidSyntax(t *testing.T) {
	raw := []byte(`[{"id": 42, "active": true}]`)
	items, err := Parse(".json", raw)
	if err != nil {
		t.Fatalf("échec Parse initial : %v", err)
	}

	serialized, err := Serialize(".json", items)
	if err != nil {
		t.Fatalf("échec Serialize : %v", err)
	}

	reloaded, err := Parse(".json", serialized)
	if err != nil || len(reloaded) != 1 || reloaded[0]["active"] != true {
		t.Fatalf("échec round-trip JSON : %v, %+v", err, reloaded)
	}

	// Syntaxe cassée
	if _, err := Parse(".json", []byte(`{"id": 1,`)); err == nil {
		t.Error("une erreur était attendue sur un JSON mal formé")
	}
}
