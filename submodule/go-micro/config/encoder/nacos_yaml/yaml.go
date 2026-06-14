package nacos_yaml

import (
	"gopkg.in/yaml.v3"

	"github.com/asim/go-micro/v3/config/encoder"
)

type nacosYamlEncoder struct{}

func (y nacosYamlEncoder) Encode(v interface{}) ([]byte, error) {
	return yaml.Marshal(v)
}

func (y nacosYamlEncoder) Decode(d []byte, v interface{}) error {
	return yaml.Unmarshal(d, v)
}

func (y nacosYamlEncoder) String() string {
	return "yaml"
}

func NewEncoder() encoder.Encoder {
	return nacosYamlEncoder{}
}
