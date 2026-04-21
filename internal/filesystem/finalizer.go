package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type CaptureFinalizer interface {
	Finalize(capturePath string) (string, error)
}

type RenameFinalizer struct{}

func NewRenameFinalizer() *RenameFinalizer {
	return &RenameFinalizer{}
}

func (f *RenameFinalizer) Finalize(capturePath string) (string, error) {
	ext := filepath.Ext(capturePath)
	base := strings.TrimSuffix(capturePath, ext)
	target := base + ".processed" + ext

	if _, err := os.Stat(target); err == nil {
		target = fmt.Sprintf("%s.processed.%s%s", base, time.Now().UTC().Format("20060102T150405Z"), ext)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("check processed capture target: %w", err)
	}

	if err := os.Rename(capturePath, target); err != nil {
		return "", fmt.Errorf("archive capture: %w", err)
	}

	return target, nil
}
