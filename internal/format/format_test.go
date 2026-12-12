package format

import (
	"testing"
)

func TestParseJSONAndYAML(t *testing.T) {
	// Cas 1 : Objet JSON unique
	singleJSON := []byte(`{"id": 1, "name": "Alice"}`)
	items, err := Parse(".json", singleJSON)
	if err != nil {
		t.Fatalf("erreur parsing JSON unique: %v", err)
	}
	if len(items) != 1 || items[0]["name"] != "Alice" {
		t.Errorf("résultat inattendu: %+v", items)
	}

	// Cas 2 : Liste YAML
	listYAML := []byte("- id: 2\n  name: Bob\n- id: 3\n  name: Charlie\n")
	items, err = Parse(".yaml", listYAML)
	if err != nil {
		t.Fatalf("erreur parsing YAML liste: %v", err)
	}
	if len(items) != 2 || items[1]["name"] != "Charlie" {
		t.Errorf("résultat inattendu: %+v", items)
	}

	// Cas 3 : Format non supporté
	if _, err := Parse(".xml", []byte("<root/>")); err == nil {
		t.Error("une erreur était attendue pour le format .xml")
	}
}
