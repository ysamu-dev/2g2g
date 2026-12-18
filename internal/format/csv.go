package format

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"sort"

	"2g2g/internal/store"
)

type csvCodec struct{}

func init() {
	Register(csvCodec{}, ".csv")
}

// Parse lit un fichier CSV avec le délimiteur par défaut (',') et transforme chaque ligne en store.Item.
func (c csvCodec) Parse(raw []byte) ([]store.Item, error) {
	return c.ParseWithComma(raw, ',')
}

// ParseWithComma lit un fichier CSV avec un délimiteur personnalisé.
func (csvCodec) ParseWithComma(raw []byte, comma rune) ([]store.Item, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return []store.Item{}, nil
	}

	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma = comma

	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("CSV header read error: %w", err)
	}

	items := make([]store.Item, 0)
	lineNum := 1
	for {
		lineNum++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("CSV read error at line %d: %w", lineNum, err)
		}

		item := make(store.Item, len(headers))
		for i, header := range headers {
			if i < len(record) {
				item[header] = record[i]
			}
		}
		items = append(items, item)
	}

	return items, nil
}

// Serialize encode la collection d'items en CSV avec le délimiteur par défaut (',').
func (c csvCodec) Serialize(items []store.Item) ([]byte, error) {
	return c.SerializeWithComma(items, ',')
}

// SerializeWithComma encode la collection d'items en CSV avec un délimiteur personnalisé.
func (csvCodec) SerializeWithComma(items []store.Item, comma rune) ([]byte, error) {
	if len(items) == 0 {
		return []byte{}, nil
	}

	// Collecte et tri alphabétique de toutes les clés présentes dans la collection
	headerSet := make(map[string]struct{})
	for _, item := range items {
		for k := range item {
			headerSet[k] = struct{}{}
		}
	}

	headers := make([]string, 0, len(headerSet))
	for k := range headerSet {
		headers = append(headers, k)
	}
	sort.Strings(headers)

	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	writer.Comma = comma

	_ = writer.Write(headers)
	for _, item := range items {
		row := make([]string, len(headers))
		for i, h := range headers {
			if val, exists := item[h]; exists && val != nil {
				row[i] = fmt.Sprintf("%v", val)
			}
		}
		_ = writer.Write(row)
	}

	writer.Flush()
	return buf.Bytes(), nil
}
