package format

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

// Codec représente un format capable de lire et d'écrire des items pivot.
type Codec interface {
	Parse(raw []byte) ([]store.Item, error)
	Serialize(items []store.Item) ([]byte, error)
}

// DelimitedCodec est implémenté par les formats acceptant un délimiteur personnalisé (ex: CSV).
type DelimitedCodec interface {
	ParseWithComma(raw []byte, comma rune) ([]store.Item, error)
	SerializeWithComma(items []store.Item, comma rune) ([]byte, error)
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
	return ParseWithDelimiter(ext, raw, "")
}

// ParseWithDelimiter décode les octets bruts en appliquant un délimiteur personnalisé si supporté.
func ParseWithDelimiter(ext string, raw []byte, delimiter string) ([]store.Item, error) {
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return nil, fmt.Errorf("unsupported input format: %s", ext)
	}
	if delimiter != "" {
		if dc, ok := codec.(DelimitedCodec); ok {
			r, _ := utf8.DecodeRuneInString(delimiter)
			return dc.ParseWithComma(raw, r)
		}
	}
	return codec.Parse(raw)
}

// Serialize encode la liste d'items selon l'extension fournie.
func Serialize(ext string, items []store.Item) ([]byte, error) {
	return SerializeWithDelimiter(ext, items, "")
}

// SerializeWithDelimiter encode la liste d'items en appliquant un délimiteur personnalisé si supporté.
func SerializeWithDelimiter(ext string, items []store.Item, delimiter string) ([]byte, error) {
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return nil, fmt.Errorf("unsupported output format: %s", ext)
	}
	if delimiter != "" {
		if dc, ok := codec.(DelimitedCodec); ok {
			r, _ := utf8.DecodeRuneInString(delimiter)
			return dc.SerializeWithComma(items, r)
		}
	}
	return codec.Serialize(items)
}

// Ext extrait l'extension normalisée d'un chemin de fichier.
func Ext(path string) string {
	return filepath.Ext(path)
}
