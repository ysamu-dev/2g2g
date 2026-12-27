package format

import (
	"slices"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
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
	expectedDefault := []string{
		".csv",
		".ini",
		".json",
		".jsonl",
		".ndjson",
		".toml",
		".tsv",
		".xml",
		".yaml",
		".yml",
	}
	if got := SupportedExtensions(); !slices.Equal(got, expectedDefault) {
		t.Errorf("SupportedExtensions() expected %v, got %v", expectedDefault, got)
	}

	for _, ext := range expectedDefault {
		if !IsSupported(ext) {
			t.Errorf("native %q extension should be supported", ext)
		}
	}
	if !IsSupported(".YML") {
		t.Error(".YML extension should be supported in a case-insensitive manner")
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

	if _, err := Parse(".unknown", []byte("raw")); err == nil {
		t.Error("an error was expected for Parse when encountering an unsupported format")
	}

	if _, err := Serialize(".unknown", nil); err == nil {
		t.Error("an error was expected for Serialize on an unsupported format")
	}
}
