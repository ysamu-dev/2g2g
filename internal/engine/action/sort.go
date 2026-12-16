package action

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"2g2g/internal/store"
)

func init() {
	Register("sort", sortItems)
}

func sortItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	field, _ := params["field"].(string)
	order, _ := params["order"].(string)
	if field == "" {
		return nil, fmt.Errorf("the 'field' parameter is required for sort")
	}

	sort.SliceStable(items, func(i, j int) bool {
		a := fmt.Sprintf("%v", items[i][field])
		b := fmt.Sprintf("%v", items[j][field])
		if strings.ToLower(order) == "desc" {
			return a > b
		}
		return a < b
	})

	return items, nil
}
