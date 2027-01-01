package action

import (
	"context"
	"fmt"
	"maps"
	"os"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/format"
	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"github.com/bmatcuk/doublestar/v4"
)

func init() {
	Register("lookup", lookupItems)
}

// lookupItems enrichit chaque élément en croisant ses données avec une source externe ('from') selon la clé ('on').
func lookupItems(_ context.Context, items []store.Item, params map[string]any) ([]store.Item, error) {
	fromPattern, _ := params["from"].(string)
	if strings.TrimSpace(fromPattern) == "" {
		return nil, fmt.Errorf("lookup action error: missing required 'from' parameter")
	}

	onSpec, _ := params["on"].(string)
	localField, foreignField, err := parseLookupOn(onSpec)
	if err != nil {
		return nil, fmt.Errorf("lookup action error: %w", err)
	}

	asField, _ := params["as"].(string)
	asField = strings.TrimSpace(asField)

	// Chargement et indexation O(1) de la table de référence
	refIndex, err := buildLookupIndex(fromPattern, foreignField)
	if err != nil {
		return nil, fmt.Errorf("lookup action error: %w", err)
	}

	out := make([]store.Item, len(items))
	for i, item := range items {
		enriched := maps.Clone(item)
		if enriched == nil {
			enriched = make(store.Item)
		}

		localVal, exists := getNestedValue(item, localField)
		if exists && localVal != nil {
			key := fmt.Sprintf("%v", localVal)
			if match, found := refIndex[key]; found {
				if asField != "" {
					enriched[asField] = maps.Clone(match)
				} else {
					for k, v := range match {
						if _, alreadySet := enriched[k]; !alreadySet {
							enriched[k] = v
						}
					}
				}
			}
		}

		out[i] = enriched
	}

	return out, nil
}

// parseLookupOn décode "champ" (identique des deux côtés) ou "champ_local=champ_etranger".
func parseLookupOn(spec string) (string, string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", "", fmt.Errorf("missing required 'on' parameter")
	}

	parts := strings.Split(spec, "=")
	if len(parts) > 2 {
		return "", "", fmt.Errorf("invalid 'on' parameter %q: expected 'field' or 'local_field=foreign_field'", spec)
	}

	local := strings.TrimSpace(parts[0])
	if local == "" {
		return "", "", fmt.Errorf("invalid 'on' parameter %q: local field cannot be empty", spec)
	}

	if len(parts) == 1 {
		return local, local, nil
	}

	foreign := strings.TrimSpace(parts[1])
	if foreign == "" {
		return "", "", fmt.Errorf("invalid 'on' parameter %q: foreign field cannot be empty", spec)
	}

	return local, foreign, nil
}

// buildLookupIndex résout le glob 'from', lit les fichiers et indexe les enregistrements par 'foreignField'.
func buildLookupIndex(pattern string, foreignField string) (map[string]store.Item, error) {
	matches, err := doublestar.FilepathGlob(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid 'from' glob pattern %q: %w", pattern, err)
	}
	if len(matches) == 0 {
		return nil, fmt.Errorf("no reference file found for %q", pattern)
	}

	index := make(map[string]store.Item)
	for _, path := range matches {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("unable to read reference file (%s): %w", path, err)
		}

		refItems, err := format.Parse(format.Ext(path), raw)
		if err != nil {
			return nil, fmt.Errorf("parsing reference file (%s): %w", path, err)
		}

		for _, refItem := range refItems {
			val, ok := getNestedValue(refItem, foreignField)
			if !ok || val == nil {
				continue
			}
			key := fmt.Sprintf("%v", val)
			if _, exists := index[key]; !exists {
				index[key] = refItem
			}
		}
	}

	return index, nil
}

// getNestedValue résout une clé simple ("client_id") ou un chemin pointé ("client.country").
func getNestedValue(item store.Item, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var current any = map[string]any(item)

	for _, part := range parts {
		switch m := current.(type) {
		case store.Item:
			val, ok := m[part]
			if !ok {
				return nil, false
			}
			current = val
		case map[string]any:
			val, ok := m[part]
			if !ok {
				return nil, false
			}
			current = val
		default:
			return nil, false
		}
	}

	return current, true
}
