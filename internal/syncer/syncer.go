package syncer

import (
	"context"
	"fmt"
	"log"

	"config-syncer/internal/config"
)

type Syncer struct {
	config *config.Config
	dryRun bool
}

func NewSyncer(cfg *config.Config, dryRun bool) *Syncer {
	return &Syncer{config: cfg, dryRun: dryRun}
}

func (s *Syncer) Sync(ctx context.Context) error {
	if s.dryRun {
		log.Println("Dry-run mode: Not making any changes")
	}
	// TO DO: implement file synchronization logic
	return nil
}