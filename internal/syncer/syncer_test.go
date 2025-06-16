package syncer

import (
	"context"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/user/config-syncer/internal/config"
)

func TestSyncer_Sync(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "syncer-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	srcDir := filepath.Join(tmpDir, "src")
	if err := os.Mkdir(srcDir, 0755); err != nil {
		t.Fatal(err)
	}

	dstDir := filepath.Join(tmpDir, "dst")
	if err := os.Mkdir(dstDir, 0755); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{}
	syncer := NewSyncer(cfg)

	if err := syncer.Sync(context.Background(), srcDir, dstDir); err != nil {
		t.Errorf("Sync() error = %v", err)
	}
}