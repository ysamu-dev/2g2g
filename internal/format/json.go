package format

import (
	"encoding/json"

	"github.com/ysamu-dev/2g2g/v2/internal/store"
)

type jsonCodec struct{}

func init() {
	Register(jsonCodec{}, ".json")
}

func (jsonCodec) Parse(raw []byte) ([]store.Item, error) {
	var data any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return normalize(data)
}

func (jsonCodec) Serialize(items []store.Item) ([]byte, error) {
	return json.MarshalIndent(items, "", "  ")
}
