package action

import (
	"context"
	// #nosec G505 -- SHA1 supporté volontairement comme fonction de hachage générique
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"maps"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

func init() {
	RegisterRow("hash", compileHash)
}

// compileHash valide l'algorithme et le sel une seule fois, puis retourne une RowFunc streaming.
func compileHash(params map[string]any) (RowFunc, error) {
	fields, err := extractStringSlice(params, "fields")
	if err != nil {
		return nil, fmt.Errorf("hash action error: %w", err)
	}

	algo := "sha256"
	if rawAlgo, exists := params["algorithm"]; exists {
		algoStr, ok := rawAlgo.(string)
		if !ok || strings.TrimSpace(algoStr) == "" {
			return nil, fmt.Errorf("hash action error: 'algorithm' parameter must be a non-empty string")
		}
		algo = strings.ToLower(strings.TrimSpace(algoStr))
	}

	h, err := newHasher(algo)
	if err != nil {
		return nil, fmt.Errorf("hash action error: %w", err)
	}

	salt := ""
	if rawSalt, exists := params["salt"]; exists {
		saltStr, ok := rawSalt.(string)
		if !ok {
			return nil, fmt.Errorf("hash action error: 'salt' parameter must be a string")
		}
		salt = saltStr
	}

	saltBytes := []byte(salt)

	return func(_ context.Context, item store.Item) ([]store.Item, error) {
		hashed := maps.Clone(item)
		if hashed == nil {
			hashed = make(store.Item)
		}

		for _, field := range fields {
			val, exists := hashed[field]
			if !exists || val == nil {
				continue
			}

			h.Reset()
			if len(saltBytes) > 0 {
				h.Write(saltBytes)
			}
			fmt.Fprintf(h, "%v", val)
			hashed[field] = hex.EncodeToString(h.Sum(nil))
		}

		return []store.Item{hashed}, nil
	}, nil
}

// newHasher instancie la fonction de hachage cryptographique demandée.
func newHasher(algo string) (hash.Hash, error) {
	switch algo {
	case "sha256":
		return sha256.New(), nil
	case "sha512":
		return sha512.New(), nil
	case "sha1":
		// #nosec G401 -- SHA1 autorisé pour le hachage de données non sensibles
		return sha1.New(), nil
	default:
		return nil, fmt.Errorf("unsupported algorithm %q: must be 'sha256', 'sha512', or 'sha1'", algo)
	}
}
