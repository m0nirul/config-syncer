package config

import (
	"encoding/json"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Files []File `json:"files" yaml:"files"`
}

type File struct {
	Source      string `json:"source" yaml:"source"`
	Destination string `json:"destination" yaml:"destination"`
}

func (c *Config) Unmarshal(data []byte, format string) error {
	switch format {
	case "json":
		return json.Unmarshal(data, c)
	case "yaml":
		return yaml.Unmarshal(data, c)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}