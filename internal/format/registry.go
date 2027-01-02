package format

import (
	"fmt"
	"io"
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

// StreamParser permet de décoder un flux item par item sans charger tout le fichier en mémoire.
type StreamParser interface {
	ParseStream(r io.Reader, emit func(store.Item) error) error
}

// StreamSerializer permet d'écrire un flux d'items directement dans un io.Writer.
type StreamSerializer interface {
	SerializeStream(w io.Writer, each func(func(store.Item) error) error) error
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

// CanParseStream indique si l'extension (sans délimiteur custom) supporte le décodage en streaming.
func CanParseStream(ext string, delimiter string) bool {
	if delimiter != "" {
		return false
	}
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return false
	}
	_, ok = codec.(StreamParser)
	return ok
}

// ParseStream décode un flux item par item via l'interface StreamParser du codec.
func ParseStream(ext string, r io.Reader, emit func(store.Item) error) error {
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return fmt.Errorf("unsupported input format: %s", ext)
	}
	sp, ok := codec.(StreamParser)
	if !ok {
		return fmt.Errorf("streaming parse not supported for format: %s", ext)
	}
	return sp.ParseStream(r, emit)
}

// CanSerializeStream indique si l'extension (sans délimiteur custom) supporte l'écriture en streaming.
func CanSerializeStream(ext string, delimiter string) bool {
	if delimiter != "" {
		return false
	}
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return false
	}
	_, ok = codec.(StreamSerializer)
	return ok
}

// SerializeStream écrit un flux d'items directement dans w via l'interface StreamSerializer du codec.
func SerializeStream(ext string, w io.Writer, each func(func(store.Item) error) error) error {
	codec, ok := registry[strings.ToLower(ext)]
	if !ok {
		return fmt.Errorf("unsupported output format: %s", ext)
	}
	ss, ok := codec.(StreamSerializer)
	if !ok {
		return fmt.Errorf("streaming serialize not supported for format: %s", ext)
	}
	return ss.SerializeStream(w, each)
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

// Unregister supprime les extensions associées du registre (utile pour nettoyer les codecs dynamiques).
func Unregister(extensions ...string) {
	for _, ext := range extensions {
		delete(registry, strings.ToLower(ext))
	}
}
