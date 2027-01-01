package format

import (
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/pelletier/go-toml/v2"
)

type tomlCodec struct{}

func init() {
	Register(tomlCodec{}, ".toml")
}

// Parse lit un document TOML (table racine unique ou tableau de tables [[items]]) et le normalise.
func (tomlCodec) Parse(raw []byte) ([]store.Item, error) {
	var data map[string]any
	if err := toml.Unmarshal(raw, &data); err != nil {
		return nil, fmt.Errorf("TOML parse error: %w", err)
	}
	if len(data) == 0 {
		return []store.Item{}, nil
	}

	// Si le fichier TOML utilise la convention [[items]], on extrait directement la liste
	if rawItems, ok := data["items"]; ok && len(data) == 1 {
		return normalize(rawItems)
	}

	return normalize(data)
}

// Serialize encode les items en TOML sous la clé racine [[items]] (ou objet unique si un seul item).
func (tomlCodec) Serialize(items []store.Item) ([]byte, error) {
	payload := map[string]any{
		"items": items,
	}
	out, err := toml.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("TOML encoding error: %w", err)
	}
	return out, nil
}
