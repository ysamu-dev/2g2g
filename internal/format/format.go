package format

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"2g2g/internal/store"

	"gopkg.in/yaml.v3"
)

func Parse(ext string, raw []byte) ([]store.Item, error) {
	switch strings.ToLower(ext) {
	case ".json":
		return parseJSON(raw)
	case ".yaml", ".yml":
		return parseYAML(raw)
	default:
		return nil, fmt.Errorf("format d'entrée non supporté: %s", ext)
	}
}

func Serialize(ext string, items []store.Item) ([]byte, error) {
	switch strings.ToLower(ext) {
	case ".json":
		return json.MarshalIndent(items, "", "  ")
	case ".yaml", ".yml":
		return yaml.Marshal(items)
	default:
		return nil, fmt.Errorf("format de sortie non supporté: %s", ext)
	}
}

func parseJSON(raw []byte) ([]store.Item, error) {
	var data any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return normalize(data)
}

func parseYAML(raw []byte) ([]store.Item, error) {
	var data any
	if err := yaml.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return normalize(data)
}

func normalize(data any) ([]store.Item, error) {
	switch v := data.(type) {
	case []any:
		res := make([]store.Item, 0, len(v))
		for _, elem := range v {
			m, ok := elem.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("élément de liste invalide: objet attendu")
			}
			res = append(res, store.Item(m))
		}
		return res, nil
	case map[string]any:
		return []store.Item{store.Item(v)}, nil
	default:
		return nil, fmt.Errorf("structure racine non supportée (objet ou liste attendu)")
	}
}

func Ext(path string) string {
	return filepath.Ext(path)
}
