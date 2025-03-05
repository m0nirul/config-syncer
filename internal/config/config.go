package config

import (
    "errors"
    "path/filepath"
)

type Config struct {
    FileFormat string
}

func DetectFileFormat(filename string) (string, error) {
    ext := filepath.Ext(filename)
    switch ext {
    case ".json":
        return "json", nil
    case ".yaml", ".yml":
        return "yaml", nil
    default:
        return "", errors.New("unsupported file format")
    }
}