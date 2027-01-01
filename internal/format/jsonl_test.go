package format

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func TestJSONLCodec(t *testing.T) {
	// 1. Parse nominal avec lignes vides
	raw := []byte("{\"id\": 1, \"name\": \"Alice\"}\n\n{\"id\": 2, \"name\": \"Bob\"}\n")
	items, err := Parse(".jsonl", raw)
	if err != nil || len(items) != 2 {
		t.Fatalf("JSONL Parse failed: len=%d err=%v", len(items), err)
	}

	// 2. Erreurs de parsing (JSON invalide, null, ligne > 64 Ko)
	if _, err := Parse(".jsonl", []byte("{invalid}\n")); err == nil {
		t.Error("expected JSONL syntax error")
	}
	if _, err := Parse(".jsonl", []byte("null\n")); err == nil {
		t.Error("expected JSONL error on null object")
	}

	oversized := strings.Repeat("a", 70*1024) + "\n"
	if _, err := Parse(".jsonl", []byte(oversized)); err == nil {
		t.Error("expected JSONL scan error on oversized line")
	}

	// 3. ParseStream : propagation d'erreur emit()
	emitErr := errors.New("emit aborted")
	if err := ParseStream(".jsonl", strings.NewReader(`{"id": 1}`+"\n"), func(store.Item) error {
		return emitErr
	}); !errors.Is(err, emitErr) {
		t.Errorf("expected emit error propagation, got: %v", err)
	}

	// 4. Serialize et SerializeStream (avec HTML non échappé)
	out, err := Serialize(".ndjson", []store.Item{{"html": "<b>ok</b>"}, {"id": 2}})
	if err != nil {
		t.Fatalf("JSONL Serialize failed: %v", err)
	}
	if !strings.Contains(string(out), "<b>ok</b>") {
		t.Errorf("expected unescaped HTML in JSONL output, got: %s", string(out))
	}

	// 5. Erreurs de sérialisation (valeur non encodable & erreur each)
	if _, err := Serialize(".jsonl", []store.Item{{"fn": func() {}}}); err == nil {
		t.Error("expected JSONL encoding error for func value")
	}

	eachErr := errors.New("each failed")
	if err := SerializeStream(".jsonl", &bytes.Buffer{}, func(func(store.Item) error) error {
		return eachErr
	}); !errors.Is(err, eachErr) {
		t.Errorf("expected each error propagation, got: %v", err)
	}
}
