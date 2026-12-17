package format

import (
	"testing"
)

func TestCSVCodec(t *testing.T) {
	// Fichier vide
	empty, err := Parse(".csv", []byte("   \n"))
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty slice on blank CSV, got err=%v items=%+v", err, empty)
	}
	emptyOut, err := Serialize(".csv", nil)
	if err != nil || len(emptyOut) != 0 {
		t.Fatalf("expected empty bytes on empty CSV serialize, got err=%v out=%q", err, string(emptyOut))
	}

	// Round-trip nominal
	rawCSV := []byte("name,city\nAlice,Paris\nBob,Lyon\n")
	items, err := Parse(".csv", rawCSV)
	if err != nil {
		t.Fatalf("unexpected CSV parse error: %v", err)
	}
	if len(items) != 2 || items[0]["name"] != "Alice" || items[1]["city"] != "Lyon" {
		t.Errorf("unexpected CSV items: %+v", items)
	}

	out, err := Serialize(".csv", items)
	if err != nil {
		t.Fatalf("unexpected CSV serialize error: %v", err)
	}
	expectedCSV := "city,name\nParis,Alice\nLyon,Bob\n"
	if string(out) != expectedCSV {
		t.Errorf("expected CSV %q, got %q", expectedCSV, string(out))
	}

	// Erreurs CSV mal formé
	if _, err := Parse(".csv", []byte("a,b\n1\n")); err == nil {
		t.Error("expected error on malformed CSV row")
	}
	if _, err := Parse(".csv", []byte("\"unclosed-quote\n")); err == nil {
		t.Error("expected error on malformed CSV header")
	}
}
