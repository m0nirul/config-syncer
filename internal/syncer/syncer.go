package syncer

import (
	"config-syncer/internal/config"
	"log"
)

type Syncer struct {
	config *config.Config
}

func NewSyncer(cfg *config.Config) *Syncer {
	return &Syncer{config: cfg}
}

func (s *Syncer) Sync() error {
	// Simplified configuration loading
	log.Println("Syncing configuration...")
	return nil
}