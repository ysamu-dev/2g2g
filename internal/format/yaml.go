package format

import (
	"github.com/ysamu-dev/2g2g/v2/internal/store"

	"gopkg.in/yaml.v3"
)

type yamlCodec struct{}

func init() {
	Register(yamlCodec{}, ".yaml", ".yml")
}

func (yamlCodec) Parse(raw []byte) ([]store.Item, error) {
	var data any
	if err := yaml.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return normalize(data)
}

func (yamlCodec) Serialize(items []store.Item) ([]byte, error) {
	return yaml.Marshal(items)
}
