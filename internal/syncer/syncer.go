package syncer

import (
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"github.com/spf13/afero"
)

type Syncer struct {
	fs afero.Fs
}

func NewSyncer() *Syncer {
	return &Syncer{
		fs: afero.NewOsFs(),
	}
}

func (s *Syncer) Sync(src, dest string) error {
	srcFiles, err := afero.ReadDir(s.fs, src)
	if err != nil {
		return err
	}

	for _, file := range srcFiles {
		srcFilePath := filepath.Join(src, file.Name())
		destFilePath := filepath.Join(dest, file.Name())

		if file.IsDir() {
			err := s.fs.MkdirAll(destFilePath, os.ModePerm)
			if err != nil {
				return err
			}
			err = s.Sync(srcFilePath, destFilePath)
			if err != nil {
				return err
			}
		} else {
			err := s.syncFile(srcFilePath, destFilePath)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Syncer) syncFile(src, dest string) error {
	data, err := afero.ReadFile(s.fs, src)
	if err != nil {
		return err
	}

	return afero.WriteFile(s.fs, dest, data, os.ModePerm)
}