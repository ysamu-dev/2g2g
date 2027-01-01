package format

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestTSVCodecParseAndSerialize(t *testing.T) {
	// 1. Parsing d'un contenu TSV nominal
	rawTSV := "id\tname\trole\n1\tAlice\tadmin\n2\tBob\tuser\n"
	items, err := Parse(".tsv", []byte(rawTSV))
	if err != nil {
		t.Fatalf("unexpected TSV parse error: %v", err)
	}

	expected := []store.Item{
		{"id": "1", "name": "Alice", "role": "admin"},
		{"id": "2", "name": "Bob", "role": "user"},
	}
	if !reflect.DeepEqual(items, expected) {
		t.Errorf("TSV parse mismatch:\ngot:  %+v\nwant: %+v", items, expected)
	}

	// 2. Sérialisation TSV avec en-têtes triés alphabétiquement et gestion des nil/absents
	toSerialize := []store.Item{
		{"name": "Charlie", "id": 3, "extra": nil},
		{"name": "Diana", "id": 4},
	}
	out, err := Serialize(".tsv", toSerialize)
	if err != nil {
		t.Fatalf("unexpected TSV serialize error: %v", err)
	}

	expectedTSV := "extra\tid\tname\n\t3\tCharlie\n\t4\tDiana\n"
	if string(out) != expectedTSV {
		t.Errorf("TSV serialize mismatch:\ngot:  %q\nwant: %q", string(out), expectedTSV)
	}

	// 3. Cas limites : entrée vide et collection vide
	emptyItems, err := Parse(".tsv", []byte("   \n\t  "))
	if err != nil || len(emptyItems) != 0 {
		t.Errorf("expected empty slice on blank TSV, got: err=%v items=%+v", err, emptyItems)
	}

	emptyOut, err := Serialize(".tsv", []store.Item{})
	if err != nil || len(emptyOut) != 0 {
		t.Errorf("expected empty bytes on empty slice, got: err=%v out=%q", err, string(emptyOut))
	}
}

func TestTSVCodecErrors(t *testing.T) {
	// 1. En-tête malformé (guillemet non fermé)
	if _, err := Parse(".tsv", []byte("\"unclosed\theader\n1\t2\n")); err == nil || !strings.Contains(err.Error(), "TSV header read error") {
		t.Errorf("expected TSV header read error, got: %v", err)
	}

	// 2. Nombre de colonnes incohérent à la ligne 2
	if _, err := Parse(".tsv", []byte("a\tb\n1\t2\t3\n")); err == nil || !strings.Contains(err.Error(), "TSV read error at line 2") {
		t.Errorf("expected TSV line 2 read error, got: %v", err)
	}
}
