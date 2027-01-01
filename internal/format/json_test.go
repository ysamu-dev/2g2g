package format

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

type failingWriter struct {
	failAfter int
	writes    int
}

func (w *failingWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes > w.failAfter {
		return 0, errors.New("simulated write error")
	}
	return len(p), nil
}

type failingReader struct{}

func (failingReader) Read(_ []byte) (int, error) {
	return 0, errors.New("simulated read error")
}

type objectThenFailReader struct {
	sentOpen bool
}

func (r *objectThenFailReader) Read(p []byte) (int, error) {
	if !r.sentOpen {
		r.sentOpen = true
		p[0] = '{'
		return 1, nil
	}
	return 0, errors.New("simulated mid-object read error")
}

func TestJSONCodec(t *testing.T) {
	// 1. Parse standard (tableau et objet unique)
	items, err := Parse(".json", []byte(`[{"id": 1, "name": "Alice"}, {"id": 2, "name": "Bob"}]`))
	if err != nil || len(items) != 2 {
		t.Fatalf("Parse array failed: len=%d err=%v", len(items), err)
	}

	single, err := Parse(".json", []byte(`{"id": 42, "name": "Solo"}`))
	if err != nil || len(single) != 1 || single[0]["name"] != "Solo" {
		t.Fatalf("Parse single object failed: items=%+v err=%v", single, err)
	}

	if _, err := Parse(".json", []byte(`{invalid`)); err == nil {
		t.Error("expected error on invalid JSON")
	}

	// 2. Serialize standard (nominal sans échappement HTML + erreur valeur non sérialisable)
	raw, err := Serialize(".json", []store.Item{{"tag": "<a>"}})
	if err != nil {
		t.Fatalf("Serialize failed: %v", err)
	}
	if !strings.Contains(string(raw), "<a>") {
		t.Errorf("expected unescaped HTML in JSON output, got: %s", string(raw))
	}

	if _, err := Serialize(".json", []store.Item{{"bad": func() {}}}); err == nil {
		t.Error("expected Serialize error for unserializable func value")
	}

	// 3. ParseStream : tableau JSON valide
	var streamed []store.Item
	err = ParseStream(".json", strings.NewReader(`[{"a": 1}, {"a": 2}]`), func(it store.Item) error {
		streamed = append(streamed, it)
		return nil
	})
	if err != nil || len(streamed) != 2 {
		t.Fatalf("ParseStream array failed: len=%d err=%v", len(streamed), err)
	}

	// 4. ParseStream : objet JSON unique (branche racine non-tableau)
	var streamedSingle []store.Item
	err = ParseStream(".json", strings.NewReader(`{"k": "v"}`), func(it store.Item) error {
		streamedSingle = append(streamedSingle, it)
		return nil
	})
	if err != nil || len(streamedSingle) != 1 || streamedSingle[0]["k"] != "v" {
		t.Fatalf("ParseStream single object failed: items=%+v err=%v", streamedSingle, err)
	}

	// 5. ParseStream : propagation d'erreur depuis emit()
	stopErr := errors.New("stop emit")
	if err := ParseStream(".json", strings.NewReader(`[{"a": 1}]`), func(store.Item) error {
		return stopErr
	}); !errors.Is(err, stopErr) {
		t.Errorf("expected emit error propagation, got: %v", err)
	}

	if err := ParseStream(".json", strings.NewReader(`{"a": 1}`), func(store.Item) error {
		return stopErr
	}); !errors.Is(err, stopErr) {
		t.Errorf("expected emit error propagation on single object, got: %v", err)
	}

	// 6. ParseStream : cas d'erreurs syntaxiques, primitif racine et flux invalides
	invalidStreams := []string{
		``,
		`[null]`,
		`[{bad}]`,
		`[{"a": 1}`,
		`[{"a": 1}] {"trailing": true}`,
		`{"broken": `,
		`123`,
		`"just a string"`,
	}
	for _, src := range invalidStreams {
		if err := ParseStream(".json", strings.NewReader(src), func(store.Item) error { return nil }); err == nil {
			t.Errorf("expected ParseStream error for input %q", src)
		}
	}

	if err := ParseStream(".json", failingReader{}, func(store.Item) error { return nil }); err == nil {
		t.Error("expected ParseStream error on failing reader")
	}
	if err := ParseStream(".json", &objectThenFailReader{}, func(store.Item) error { return nil }); err == nil {
		t.Error("expected ParseStream error on mid-object read failure")
	}

	// 7. SerializeStream : liste vide et liste multiple
	var emptyOut bytes.Buffer
	err = SerializeStream(".json", &emptyOut, func(func(store.Item) error) error { return nil })
	if err != nil || emptyOut.String() != "[]" {
		t.Errorf("expected '[]' for empty SerializeStream, got %q (err=%v)", emptyOut.String(), err)
	}

	var multiOut bytes.Buffer
	err = SerializeStream(".json", &multiOut, func(yield func(store.Item) error) error {
		if err := yield(store.Item{"id": 1}); err != nil {
			return err
		}
		return yield(store.Item{"id": 2})
	})
	if err != nil {
		t.Fatalf("SerializeStream multi failed: %v", err)
	}
	reparsed, err := Parse(".json", multiOut.Bytes())
	if err != nil || len(reparsed) != 2 {
		t.Fatalf("SerializeStream output not valid JSON: len=%d err=%v raw=%s", len(reparsed), err, multiOut.String())
	}

	// 8. SerializeStream : erreurs d'écriture à chaque étape et erreur d'itération
	// Écriture 1 : "[\n", Écriture 2 : item 1, Écriture 3 : ",\n", Écriture 4 : item 2, Écriture 5 : "\n]"
	for failAt := 0; failAt <= 4; failAt++ {
		if err := SerializeStream(".json", &failingWriter{failAfter: failAt}, func(yield func(store.Item) error) error {
			if err := yield(store.Item{"id": 1}); err != nil {
				return err
			}
			return yield(store.Item{"id": 2})
		}); err == nil {
			t.Errorf("expected write error when failing after %d writes", failAt)
		}
	}

	if err := SerializeStream(".json", &bytes.Buffer{}, func(yield func(store.Item) error) error {
		return yield(store.Item{"bad": func() {}})
	}); err == nil {
		t.Error("expected encoding error on unserializable value")
	}
}
