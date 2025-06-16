package syncer

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"

	"github.com/user/config-syncer/internal/config"
)

type Syncer struct {
	config *config.Config
}

func NewSyncer(cfg *config.Config) *Syncer {
	return &Syncer{config: cfg}
}

func (s *Syncer) Sync(ctx context.Context, src, dst string) error {
	files, err := ioutil.ReadDir(src)
	if err != nil {
		return fmt.Errorf("failed to read source directory: %w", err)
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		srcFile := filepath.Join(src, file.Name())
		dstFile := filepath.Join(dst, file.Name())

		data, err := ioutil.ReadFile(srcFile)
		if err != nil {
			return fmt.Errorf("failed to read source file: %w", err)
		}

		if err := ioutil.WriteFile(dstFile, data, 0644); err != nil {
			return fmt.Errorf("failed to write destination file: %w", err)
		}
	}

	return nil
}