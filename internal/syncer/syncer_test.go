package syncer

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"

	"github.com/config-syncer/config-syncer/internal/config"
)

func TestSyncer_Sync(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "syncer-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	sourceFile := filepath.Join(tmpDir, "source.txt")
	sourceContent := []byte("test content")
	err = ioutil.WriteFile(sourceFile, sourceContent, 0644)
	if err != nil {
		t.Fatal(err)
	}

	destDir := filepath.Join(tmpDir, "dest")
	destFile := filepath.Join(destDir, "dest.txt")

	cfg := config.Config{
		Files: []config.File{
			{
				Source:        sourceFile,
				Destinations: []string{destFile},
			},
		},
	}

	syncer := NewSyncer(cfg, true)
	err = syncer.Sync()
	if err != nil {
		t.Fatal(err)
	}

	// Check that dest file was not created in dry-run mode
	_, err = os.Stat(destFile)
	if !os.IsNotExist(err) {
		t.Errorf("expected dest file to not exist, got err %v", err)
	}
}