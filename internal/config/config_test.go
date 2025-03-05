package config

import (
    "testing"
)

func TestDetectFileFormat(t *testing.T) {
    tests := []struct {
        filename string
        want     string
        wantErr bool
    }{{
        filename: "config.json",
        want:     "json",
    }, {
        filename: "config.yaml",
        want:     "yaml",
    }, {
        filename: "config.yml",
        want:     "yaml",
    }, {
        filename: "config.txt",
        wantErr:  true,
    }}
    for _, tt := range tests {
        got, err := DetectFileFormat(tt.filename)
        if (err != nil) != tt.wantErr {
            t.Errorf("DetectFileFormat() error = %v, wantErr %v", err, tt.wantErr)
            continue
        }
        if got != tt.want {
            t.Errorf("DetectFileFormat() got = %v, want %v", got, tt.want)
        }
    }
}