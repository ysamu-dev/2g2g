package format

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"sort"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

type delimitedCodec struct {
	defaultComma rune
	label        string
}

func init() {
	Register(delimitedCodec{defaultComma: ',', label: "CSV"}, ".csv")
	Register(delimitedCodec{defaultComma: '\t', label: "TSV"}, ".tsv")
}

// Parse lit un fichier délimité (CSV ou TSV) avec son séparateur par défaut.
func (c delimitedCodec) Parse(raw []byte) ([]store.Item, error) {
	return c.ParseWithComma(raw, c.defaultComma)
}

// ParseWithComma lit un fichier délimité avec un séparateur personnalisé.
func (c delimitedCodec) ParseWithComma(raw []byte, comma rune) ([]store.Item, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return []store.Item{}, nil
	}

	reader := csv.NewReader(bytes.NewReader(raw))
	reader.Comma = comma

	headers, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("%s header read error: %w", c.label, err)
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
			return nil, fmt.Errorf("%s read error at line %d: %w", c.label, lineNum, err)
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

// Serialize encode la collection d'items avec le séparateur par défaut du format.
func (c delimitedCodec) Serialize(items []store.Item) ([]byte, error) {
	return c.SerializeWithComma(items, c.defaultComma)
}

// SerializeWithComma encode la collection d'items avec un séparateur personnalisé.
func (c delimitedCodec) SerializeWithComma(items []store.Item, comma rune) ([]byte, error) {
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
