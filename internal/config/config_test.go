package config

import (
    "testing"
)

func TestNewConfig(t *testing.T) {
    config := NewConfig("path/to/file", "json")
    if config.FilePath != "path/to/file" || config.FileType != "json" {
        t.Errorf("Expected FilePath 'path/to/file' and FileType 'json', got %+v", config)
    }
}