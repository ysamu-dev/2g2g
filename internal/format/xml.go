package format

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

type xmlCodec struct{}

func init() {
	Register(xmlCodec{}, ".xml")
}

// Parse lit un document XML (<root><item><key>val</key>...</item></root>) et le convertit en items.
func (xmlCodec) Parse(raw []byte) ([]store.Item, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return []store.Item{}, nil
	}

	decoder := xml.NewDecoder(bytes.NewReader(raw))
	items := make([]store.Item, 0)

	// Recherche de la balise racine
	var rootName string
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return items, nil
		}
		if err != nil {
			return nil, fmt.Errorf("XML parse error: %w", err)
		}
		if start, ok := tok.(xml.StartElement); ok {
			rootName = start.Name.Local
			break
		}
	}

	// Lecture de chaque élément enfant direct de la racine
	for {
		tok, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("XML parse error: %w", err)
		}

		switch el := tok.(type) {
		case xml.EndElement:
			if el.Name.Local == rootName {
				return items, nil
			}
		case xml.StartElement:
			item, err := parseXMLItem(decoder, el.Name.Local)
			if err != nil {
				return nil, err
			}
			items = append(items, item)
		}
	}
}

func parseXMLItem(decoder *xml.Decoder, itemTag string) (store.Item, error) {
	item := make(store.Item)
	var currentField string
	var textBuf strings.Builder

	for {
		tok, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("XML item parse error: %w", err)
		}

		switch t := tok.(type) {
		case xml.StartElement:
			currentField = t.Name.Local
			textBuf.Reset()
		case xml.CharData:
			if currentField != "" {
				textBuf.Write(t)
			}
		case xml.EndElement:
			if t.Name.Local == itemTag {
				return item, nil
			}
			if currentField == t.Name.Local {
				item[currentField] = strings.TrimSpace(textBuf.String())
				currentField = ""
			}
		}
	}
}

// Serialize encode les items sous forme d'un document XML <items><item>...</item></items>.
func (xmlCodec) Serialize(items []store.Item) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString(xml.Header)
	buf.WriteString("<items>\n")

	for _, item := range items {
		buf.WriteString("  <item>\n")

		keys := make([]string, 0, len(item))
		for k := range item {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, k := range keys {
			val := item[k]
			if val == nil {
				continue
			}
			var escaped bytes.Buffer
			_ = xml.EscapeText(&escaped, []byte(fmt.Sprintf("%v", val)))
			fmt.Fprintf(&buf, "    <%s>%s</%s>\n", k, escaped.String(), k)
		}

		buf.WriteString("  </item>\n")
	}

	buf.WriteString("</items>\n")
	return buf.Bytes(), nil
}
