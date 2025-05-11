package config

import (
	"testing"
)

func TestConfigUnmarshal(t *testing.T) {
	data := []byte(`files:
  - source: source1
    destination: dest1
  - source: source2
    destination: dest2`)
	var c Config
	err := c.Unmarshal(data, "yaml")
	if err != nil {
		t.Errorf("Unmarshal error: %v", err)
	}
	if len(c.Files) != 2 {
		t.Errorf("expected 2 files, got %d", len(c.Files))
	}
}