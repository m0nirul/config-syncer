package syncer

import (
	"context"
	"testing"

	"config-syncer/internal/config"
)

func TestSyncer_Sync(t *testing.T) {
	tests := []struct {
		name   string
		dryRun bool
	}{
		{"dry-run mode", true},
		{"normal mode", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{}
			s := NewSyncer(cfg, tt.dryRun)
			if err := s.Sync(context.Background()); err != nil {
				t.Errorf("Sync() error = %v", err)
			}
		})
	}
}