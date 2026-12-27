package format

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

type jsonlCodec struct{}

func init() {
	Register(jsonlCodec{}, ".jsonl", ".ndjson")
}

// Parse lit un flux JSON Lines (un objet JSON par ligne) et le convertit en items pivot.
func (jsonlCodec) Parse(raw []byte) ([]store.Item, error) {
	items := make([]store.Item, 0)
	scanner := bufio.NewScanner(bytes.NewReader(raw))

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		var obj map[string]any
		if err := json.Unmarshal([]byte(line), &obj); err != nil {
			return nil, fmt.Errorf("invalid JSONL at line %d: %w", lineNum, err)
		}
		if obj == nil {
			return nil, fmt.Errorf("invalid JSONL at line %d: expected JSON object, got null", lineNum)
		}
		items = append(items, store.Item(obj))
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("JSONL scan error: %w", err)
	}

	return items, nil
}

// Serialize encode chaque item sous forme d'une ligne JSON compacte terminée par '\n'.
func (jsonlCodec) Serialize(items []store.Item) ([]byte, error) {
	var buf bytes.Buffer
	for i, item := range items {
		lineBytes, err := json.Marshal(item)
		if err != nil {
			return nil, fmt.Errorf("JSONL encoding error at item %d: %w", i, err)
		}
		buf.Write(lineBytes)
		buf.WriteByte('\n')
	}
	return buf.Bytes(), nil
}
