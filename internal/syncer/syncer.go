package syncer

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/config-syncer/config-syncer/internal/config"
)

type Syncer struct {
	config config.Config
	dryRun bool
}

func NewSyncer(cfg config.Config, dryRun bool) *Syncer {
	return &Syncer{config: cfg, dryRun: dryRun}
}

func (s *Syncer) Sync() error {
	for _, file := range s.config.Files {
		sourceContent, err := ioutil.ReadFile(file.Source)
		if err != nil {
			return err
		}

		for _, dest := range file.Destinations {
			err = s.syncFile(sourceContent, dest)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Syncer) syncFile(sourceContent []byte, dest string) error {
	if s.dryRun {
		currentContent, err := ioutil.ReadFile(dest)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		if string(sourceContent) != string(currentContent) {
			log.Printf("Dry-run: would update %s\n", dest)
			return nil
		}
		log.Printf("Dry-run: no changes to %s\n", dest)
		return nil
	}

	err := os.MkdirAll(filepath.Dir(dest), os.ModePerm)
	if err != nil {
		return err
	}

	err = ioutil.WriteFile(dest, sourceContent, 0644)
	if err != nil {
		return err
	}
	log.Printf("Updated %s\n", dest)
	return nil
}