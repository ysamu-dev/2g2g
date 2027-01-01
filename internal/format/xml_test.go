package format

import (
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestXMLCodec(t *testing.T) {
	// Fichier vide ou sans élément
	empty, err := Parse(".xml", []byte("   "))
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty slice on blank XML, got err=%v items=%+v", err, empty)
	}
	commentOnly, err := Parse(".xml", []byte("<!-- empty -->"))
	if err != nil || len(commentOnly) != 0 {
		t.Fatalf("expected empty slice on comment-only XML, got err=%v", err)
	}

	// Round-trip nominal
	items := []store.Item{
		{"name": "Alice & Co", "city": "Paris", "ignored": nil},
		{"name": "Bob", "city": "Lyon"},
	}
	xmlBytes, err := Serialize(".xml", items)
	if err != nil {
		t.Fatalf("unexpected XML serialize error: %v", err)
	}

	reparsed, err := Parse(".xml", xmlBytes)
	if err != nil {
		t.Fatalf("unexpected XML parse error: %v", err)
	}
	if len(reparsed) != 2 || reparsed[0]["name"] != "Alice & Co" || reparsed[1]["city"] != "Lyon" {
		t.Errorf("unexpected XML round-trip items: %+v", reparsed)
	}

	// Erreurs XML
	if _, err := Parse(".xml", []byte("<items><item><name>unclosed</items>")); err == nil {
		t.Error("expected error on unclosed XML tag")
	}
	if _, err := Parse(".xml", []byte("<items><item><name>Alice</name></item>")); err == nil {
		t.Error("expected error on unclosed root XML tag")
	}
	if _, err := Parse(".xml", []byte("<broken")); err == nil {
		t.Error("expected error on malformed XML root")
	}
}
