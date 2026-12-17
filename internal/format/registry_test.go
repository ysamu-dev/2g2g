package format

import (
	"slices"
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
	// Vérifie la liste triée des extensions natives enregistrées par défaut
	expectedDefault := []string{".json", ".yaml", ".yml"}
	if got := SupportedExtensions(); !slices.Equal(got, expectedDefault) {
		t.Errorf("SupportedExtensions() expected %v, got %v", expectedDefault, got)
	}

	if !IsSupported(".json") || !IsSupported(".yaml") || !IsSupported(".YML") {
		t.Error("native .json, .yaml, and .yml extensions should be supported")
	}

	if IsSupported(".unknown") {
		t.Error("the .unknown extension should not be supported.")
	}

	// Enregistrement d'un codec personnalisé (nettoyé en fin de test)
	Register(mockCodec{}, ".mock")
	t.Cleanup(func() { delete(registry, ".mock") })

	if !IsSupported(".MOCK") {
		t.Error("the registered .mock extension should be detected in a case-insensitive manner.")
	}

	items, err := Parse(".mock", []byte("hello"))
	if err != nil || len(items) != 1 || items[0]["raw"] != "hello" {
		t.Fatalf("parse failure with custom codec: %v, %+v", err, items)
	}

	out, err := Serialize(".mock", items)
	if err != nil || string(out) != "mock_out" {
		t.Fatalf("serialization failure with custom codec: %v, %s", err, string(out))
	}
}

func TestRegistryErrorsAndExt(t *testing.T) {
	if Ext("data/users.YAML") != ".YAML" {
		t.Errorf("unexpected extension: %s", Ext("data/users.YAML"))
	}

	if _, err := Parse(".xml", []byte("<root/>")); err == nil {
		t.Error("an error was expected for Parse when encountering an unsupported format")
	}

	if _, err := Serialize(".xml", nil); err == nil {
		t.Error("an error was expected for Serialize on an unsupported format")
	}
}
