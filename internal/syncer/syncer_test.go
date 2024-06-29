package syncer

import (
    "testing"
)

func TestNewSyncer(t *testing.T) {
    syncer := NewSyncer()
    if syncer == nil {
        t.Errorf("expected syncer to not be nil")
    }
}
