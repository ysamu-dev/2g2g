package format

import (
	"fmt"

	"2g2g/internal/store"
)

// normalize unifie un objet unique ou une liste en []store.Item.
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
