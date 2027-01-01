package format

import (
	"fmt"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

// normalize unifie un objet unique ou une liste en []store.Item.
func normalize(data any) ([]store.Item, error) {
	switch v := data.(type) {
	case []any:
		res := make([]store.Item, 0, len(v))
		for _, elem := range v {
			m, ok := elem.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("invalid list item: expected object")
			}
			res = append(res, store.Item(m))
		}
		return res, nil
	case map[string]any:
		//return []store.Item{store.Item(v)}, nil
		return []store.Item{v}, nil
	default:
		return nil, fmt.Errorf("unsupported root structure (object or list expected)")
	}
}
