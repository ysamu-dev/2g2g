package format

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

type iniCodec struct{}

func init() {
	Register(iniCodec{}, ".ini")
}

// Parse lit un fichier INI (clés globales et sections [section]) et retourne un store.Item structuré.
func (iniCodec) Parse(raw []byte) ([]store.Item, error) {
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	root := make(store.Item)
	var currentSection map[string]any

	for i, rawLine := range lines {
		lineNum := i + 1
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}

		// Déclaration de section : [section]
		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("INI syntax error at line %d: unclosed section header %q", lineNum, line)
			}
			secName := strings.TrimSpace(line[1 : len(line)-1])
			if secName == "" {
				return nil, fmt.Errorf("INI syntax error at line %d: empty section name", lineNum)
			}
			secMap, exists := root[secName].(map[string]any)
			if !exists {
				secMap = make(map[string]any)
				root[secName] = secMap
			}
			currentSection = secMap
			continue
		}

		// Paire clé = valeur
		sepIdx := strings.IndexByte(line, '=')
		if sepIdx <= 0 {
			return nil, fmt.Errorf("INI syntax error at line %d: expected 'key = value', got %q", lineNum, line)
		}

		key := strings.TrimSpace(line[:sepIdx])
		val := unquoteINIValue(strings.TrimSpace(line[sepIdx+1:]))

		if currentSection != nil {
			currentSection[key] = val
		} else {
			root[key] = val
		}
	}

	if len(root) == 0 {
		return []store.Item{}, nil
	}
	return []store.Item{root}, nil
}

// unquoteINIValue retire les guillemets simples ou doubles entourant une valeur INI.
func unquoteINIValue(val string) string {
	if len(val) >= 2 {
		if (val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'') {
			return val[1 : len(val)-1]
		}
	}
	return val
}

// Serialize encode la collection d'items au format INI déterministe.
func (iniCodec) Serialize(items []store.Item) ([]byte, error) {
	if len(items) == 0 {
		return []byte{}, nil
	}

	var buf bytes.Buffer
	if len(items) == 1 {
		writeINIItem(&buf, "", items[0])
		return buf.Bytes(), nil
	}

	for i, item := range items {
		if i > 0 {
			buf.WriteByte('\n')
		}
		writeINIItem(&buf, fmt.Sprintf("item_%d", i), item)
	}
	return buf.Bytes(), nil
}

// writeINIItem sérialise un store.Item avec préfixe de section optionnel.
func writeINIItem(buf *bytes.Buffer, prefix string, item store.Item) {
	keys := make([]string, 0, len(item))
	for k := range item {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var scalarKeys, sectionKeys []string
	for _, k := range keys {
		switch item[k].(type) {
		case map[string]any, store.Item:
			sectionKeys = append(sectionKeys, k)
		default:
			scalarKeys = append(scalarKeys, k)
		}
	}

	if len(scalarKeys) > 0 {
		if prefix != "" {
			fmt.Fprintf(buf, "[%s]\n", prefix)
		}
		for _, k := range scalarKeys {
			if item[k] == nil {
				fmt.Fprintf(buf, "%s =\n", k)
			} else {
				fmt.Fprintf(buf, "%s = %v\n", k, item[k])
			}
		}
	}

	for _, sec := range sectionKeys {
		if buf.Len() > 0 {
			buf.WriteByte('\n')
		}
		secHeader := sec
		if prefix != "" {
			secHeader = prefix + "." + sec
		}
		fmt.Fprintf(buf, "[%s]\n", secHeader)

		var sub map[string]any
		if m, ok := item[sec].(map[string]any); ok {
			sub = m
		} else if st, ok := item[sec].(store.Item); ok {
			sub = map[string]any(st)
		}

		subKeys := make([]string, 0, len(sub))
		for k := range sub {
			subKeys = append(subKeys, k)
		}
		sort.Strings(subKeys)

		for _, k := range subKeys {
			if sub[k] == nil {
				fmt.Fprintf(buf, "%s =\n", k)
			} else {
				fmt.Fprintf(buf, "%s = %v\n", k, sub[k])
			}
		}
	}
}
