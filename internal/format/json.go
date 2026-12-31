package format

import (
	"bufio"
	"bytes"
	"fmt"
	"io"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/goccy/go-json"
)

type jsonCodec struct{}

func init() {
	Register(jsonCodec{}, ".json")
}

func (jsonCodec) Parse(raw []byte) ([]store.Item, error) {
	var data any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return normalize(data)
}

// ParseStream lit un tableau JSON `[ {...}, {...} ]` (ou un objet unique `{...}`) en streaming O(1).
func (jsonCodec) ParseStream(r io.Reader, emit func(store.Item) error) error {
	br := bufio.NewReaderSize(r, 256*1024)
	dec := json.NewDecoder(br)

	tok, err := dec.Token()
	if err != nil {
		return err
	}

	if delim, ok := tok.(json.Delim); ok && delim == '[' {
		for dec.More() {
			var obj map[string]any
			if err := dec.Decode(&obj); err != nil {
				return err
			}
			if obj == nil {
				return fmt.Errorf("expected JSON object in array, got null")
			}
			if err := emit(store.Item(obj)); err != nil {
				return err
			}
		}
		// Consomme le ']' fermant et vérifie l'absence de données parasites
		if _, err := dec.Token(); err != nil {
			return err
		}
		var trailing any
		if err := dec.Decode(&trailing); err != io.EOF {
			return fmt.Errorf("unexpected trailing JSON data")
		}
		return nil
	}

	// Cas d'un document JSON racine non-tableau (ex: objet unique `{...}`) :
	// on réassemble le flux complet et on passe par la normalisation standard.
	rawRest, err := io.ReadAll(io.MultiReader(dec.Buffered(), br))
	if err != nil {
		return err
	}
	var prefix bytes.Buffer
	if err := json.NewEncoder(&prefix).Encode(tok); err != nil {
		return err
	}
	full := append(bytes.TrimSpace(prefix.Bytes()), rawRest...)
	items, err := (jsonCodec{}).Parse(full)
	if err != nil {
		return err
	}
	for _, item := range items {
		if err := emit(item); err != nil {
			return err
		}
	}
	return nil
}

func (jsonCodec) Serialize(items []store.Item) ([]byte, error) {
	var buf bytes.Buffer
	buf.Grow(len(items) * 160)

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(items); err != nil {
		return nil, err
	}
	res := buf.Bytes()
	if len(res) > 0 && res[len(res)-1] == '\n' {
		res = res[:len(res)-1]
	}
	return res, nil
}

// SerializeStream écrit un tableau JSON valide item par item sans matérialiser tout le slice en mémoire.
func (jsonCodec) SerializeStream(w io.Writer, each func(func(store.Item) error) error) error {
	if _, err := io.WriteString(w, "[\n"); err != nil {
		return err
	}

	var itemBuf bytes.Buffer
	enc := json.NewEncoder(&itemBuf)
	enc.SetEscapeHTML(false)

	first := true
	err := each(func(item store.Item) error {
		if !first {
			if _, err := io.WriteString(w, ",\n"); err != nil {
				return err
			}
		}
		first = false

		itemBuf.Reset()
		if _, err := io.WriteString(&itemBuf, "  "); err != nil {
			return err
		}
		if err := enc.Encode(item); err != nil {
			return err
		}
		_, err := w.Write(bytes.TrimRight(itemBuf.Bytes(), "\n"))
		return err
	})
	if err != nil {
		return err
	}

	if first {
		// Tableau vide : remplace "[\n" par "[]"
		_, err := io.WriteString(w, "]")
		return err
	}
	_, err = io.WriteString(w, "\n]")
	return err
}
