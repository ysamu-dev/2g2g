package format

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"2g2g/internal/store"
)

// Codec représente un format capable de lire et d'écrire des items pivot.
type Codec interface {
	Parse(raw []byte) ([]store.Item, error)
	Serialize(items []store.Item) ([]byte, error)
}

var registry = make(map[string]Codec)

// Register associe une ou plusieurs extensions (ex: ".yaml", ".yml") à un Codec.
func Register(codec Codec, extensions ...string) {
	for _, ext := range extensions {
		registry[strings.ToLower(ext)] = codec
	}
}

// IsSupported vérifie si une extension est prise en charge.
func IsSupported(ext string) bool {
	_, ok := registry[strings.ToLower(ext)]
	return ok
}

// SupportedExtensions retourne la liste triée des extensions de fichiers enregistrées.
func SupportedExtensions() []string {
	exts := make([]string, 0, len(registry))
	for ext := range registry {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	return exts
}

// Parse décode les octets bruts selon l'extension fournie.
func Parse(ext string, raw []byte) ([]store.Item, error) {
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return nil, fmt.Errorf("unsupported input format: %s", ext)
	}
	return codec.Parse(raw)
}

// Serialize encode la liste d'items selon l'extension fournie.
func Serialize(ext string, items []store.Item) ([]byte, error) {
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return nil, fmt.Errorf("unsupported output format: %s", ext)
	}
	return codec.Serialize(items)
}

// Ext extrait l'extension normalisée d'un chemin de fichier.
func Ext(path string) string {
	return filepath.Ext(path)
}
