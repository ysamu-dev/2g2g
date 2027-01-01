package format

import (
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestTOMLCodec(t *testing.T) {
	// Fichier TOML vide
	empty, err := Parse(".toml", []byte(""))
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty slice on empty TOML, got err=%v items=%+v", err, empty)
	}

	// Table racine unique
	singleTOML := []byte("name = \"Alice\"\nrole = \"admin\"\n")
	singleItems, err := Parse(".toml", singleTOML)
	if err != nil || len(singleItems) != 1 || singleItems[0]["name"] != "Alice" {
		t.Fatalf("unexpected single TOML parse result: err=%v items=%+v", err, singleItems)
	}

	// Convention [[items]] et round-trip Serialize -> Parse
	serialized, err := Serialize(".toml", []store.Item{
		{"name": "Alice", "score": int64(10)},
		{"name": "Bob", "score": int64(20)},
	})
	if err != nil {
		t.Fatalf("unexpected TOML serialize error: %v", err)
	}

	reparsed, err := Parse(".toml", serialized)
	if err != nil || len(reparsed) != 2 || reparsed[1]["name"] != "Bob" {
		t.Fatalf("unexpected TOML round-trip result: err=%v items=%+v", err, reparsed)
	}

	// Erreurs TOML
	if _, err := Parse(".toml", []byte("invalid = [unclosed")); err == nil {
		t.Error("expected error on invalid TOML syntax")
	}
	if _, err := Serialize(".toml", []store.Item{{"bad": func() {}}}); err == nil {
		t.Error("expected error on unsupported TOML type")
	}
}
