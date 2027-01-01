package format

import (
	"bufio"
	"bytes"
	"fmt"
	"io"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/goccy/go-json"
)

type jsonlCodec struct{}

func init() {
	Register(jsonlCodec{}, ".jsonl", ".ndjson")
}

func (jsonlCodec) Parse(raw []byte) ([]store.Item, error) {
	estLines := max(bytes.Count(raw, []byte{'\n'}), 16)
	items := make([]store.Item, 0, estLines)

	err := (jsonlCodec{}).ParseStream(bytes.NewReader(raw), func(item store.Item) error {
		items = append(items, item)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

// ParseStream lit un flux JSON Lines ligne par ligne sans charger tout le fichier en mémoire.
func (jsonlCodec) ParseStream(r io.Reader, emit func(store.Item) error) error {
	scanner := bufio.NewScanner(r)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}

		var obj map[string]any
		if err := json.Unmarshal(line, &obj); err != nil {
			return fmt.Errorf("invalid JSONL at line %d: %w", lineNum, err)
		}
		if obj == nil {
			return fmt.Errorf("invalid JSONL at line %d: expected JSON object, got null", lineNum)
		}
		if err := emit(store.Item(obj)); err != nil {
			return err
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("JSONL scan error: %w", err)
	}
	return nil
}

func (jsonlCodec) Serialize(items []store.Item) ([]byte, error) {
	var buf bytes.Buffer
	buf.Grow(len(items) * 128)

	err := (jsonlCodec{}).SerializeStream(&buf, func(yield func(store.Item) error) error {
		for _, item := range items {
			if err := yield(item); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// SerializeStream encode chaque item en streaming sur w sans échappement HTML.
func (jsonlCodec) SerializeStream(w io.Writer, each func(func(store.Item) error) error) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)

	written := 0
	return each(func(item store.Item) error {
		if err := enc.Encode(item); err != nil {
			return fmt.Errorf("JSONL encoding error at item %d: %w", written, err)
		}
		written++
		return nil
	})
}
