package syncer

import (
	"context"
	"testing"

	"github.com/user/config-syncer/internal/config"
)

func TestSyncerSync(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		s := &Syncer{config: nil}
		err := s.Sync(context.Background())
		if err == nil {
			t.Errorf("expected error, got nil")
		}
	})
}