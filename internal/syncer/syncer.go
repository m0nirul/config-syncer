package syncer

import (
	"context"
	"fmt"
	"log"

	"github.com/user/config-syncer/internal/config"
)

type Syncer struct {
	config *config.Config
}

func NewSyncer(cfg *config.Config) *Syncer {
	if cfg == nil {
		log.Println("warning: config is nil")
	}
	return &Syncer{config: cfg}
}

func (s *Syncer) Sync(ctx context.Context) error {
	if s.config == nil {
		return fmt.Errorf("config is nil")
	}
	// ... rest of the Sync function
}