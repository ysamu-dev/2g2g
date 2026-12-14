package format

import (
	"testing"

	"2g2g/internal/store"
)

type mockCodec struct{}

func (mockCodec) Parse(raw []byte) ([]store.Item, error) {
	return []store.Item{{"raw": string(raw)}}, nil
}

func (mockCodec) Serialize(items []store.Item) ([]byte, error) {
	return []byte("mock_out"), nil
}

func TestRegistrySupportedAndCustomCodec(t *testing.T) {
	if !IsSupported(".json") || !IsSupported(".yaml") || !IsSupported(".YML") {
		t.Error("les extensions natives .json, .yaml et .yml devraient être supportées")
	}

	if IsSupported(".unknown") {
		t.Error("l'extension .unknown ne devrait pas être supportée")
	}

	// Enregistrement d'un codec personnalisé
	Register(mockCodec{}, ".mock")
	if !IsSupported(".MOCK") {
		t.Error("l'extension enregistrée .mock devrait être détectée sans tenir compte de la casse")
	}

	items, err := Parse(".mock", []byte("hello"))
	if err != nil || len(items) != 1 || items[0]["raw"] != "hello" {
		t.Fatalf("échec Parse avec codec custom : %v, %+v", err, items)
	}

	out, err := Serialize(".mock", items)
	if err != nil || string(out) != "mock_out" {
		t.Fatalf("échec Serialize avec codec custom : %v, %s", err, string(out))
	}
}

func TestRegistryErrorsAndExt(t *testing.T) {
	if Ext("data/users.YAML") != ".YAML" {
		t.Errorf("extension inattendue : %s", Ext("data/users.YAML"))
	}

	if _, err := Parse(".xml", []byte("<root/>")); err == nil {
		t.Error("une erreur était attendue pour Parse sur un format non supporté")
	}

	if _, err := Serialize(".xml", nil); err == nil {
		t.Error("une erreur était attendue pour Serialize sur un format non supporté")
	}
}
