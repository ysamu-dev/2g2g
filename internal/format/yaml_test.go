package format

import (
	"testing"
)

func TestYAMLParseSingleAndList(t *testing.T) {
	// Cas 1 : Objet YAML unique (.yaml)
	single := []byte("id: 10\nrole: admin\n")
	items, err := Parse(".yaml", single)
	if err != nil {
		t.Fatalf("erreur parsing YAML unique : %v", err)
	}
	if len(items) != 1 || items[0]["role"] != "admin" {
		t.Errorf("résultat inattendu : %+v", items)
	}

	// Cas 2 : Liste YAML (.yml)
	list := []byte("- name: Bob\n- name: Charlie\n")
	items, err = Parse(".yml", list)
	if err != nil {
		t.Fatalf("erreur parsing liste YAML : %v", err)
	}
	if len(items) != 2 || items[1]["name"] != "Charlie" {
		t.Errorf("résultat inattendu : %+v", items)
	}
}

func TestYAMLRoundTripAndInvalidSyntax(t *testing.T) {
	raw := []byte("- city: Paris\n  zip: 75001\n")
	items, err := Parse(".yaml", raw)
	if err != nil {
		t.Fatalf("échec Parse initial : %v", err)
	}

	serialized, err := Serialize(".yaml", items)
	if err != nil {
		t.Fatalf("échec Serialize : %v", err)
	}

	reloaded, err := Parse(".yaml", serialized)
	if err != nil || len(reloaded) != 1 || reloaded[0]["city"] != "Paris" {
		t.Fatalf("échec round-trip YAML : %v, %+v", err, reloaded)
	}

	// Indentation / syntaxe invalide
	if _, err := Parse(".yaml", []byte("key: [unclosed")); err == nil {
		t.Error("une erreur était attendue sur un YAML mal formé")
	}
}
