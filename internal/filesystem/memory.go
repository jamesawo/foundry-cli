package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"foundry-memory/internal/models"
)

type MemoryWriter struct{}

func NewMemoryWriter() *MemoryWriter {
	return &MemoryWriter{}
}

func (w *MemoryWriter) Write(memoryDir string, result models.ClassificationResult) error {
	if err := os.MkdirAll(memoryDir, 0o755); err != nil {
		return fmt.Errorf("create memory directory: %w", err)
	}

	if err := appendUniqueLines(filepath.Join(memoryDir, "semantic.md"), result.Semantic); err != nil {
		return err
	}
	if err := appendUniqueLines(filepath.Join(memoryDir, "episodic.md"), result.Episodic); err != nil {
		return err
	}
	if err := appendUniqueLines(filepath.Join(memoryDir, "procedural.md"), result.Procedural); err != nil {
		return err
	}

	return nil
}

func appendUniqueLines(path string, entries []string) error {
	if len(entries) == 0 {
		return nil
	}

	existing := map[string]struct{}{}
	if data, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			trimmed := strings.TrimSpace(strings.TrimPrefix(line, "-"))
			if trimmed != "" {
				existing[trimmed] = struct{}{}
			}
		}
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("read memory file %s: %w", path, err)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open memory file %s: %w", path, err)
	}
	defer file.Close()

	for _, entry := range entries {
		trimmed := strings.TrimSpace(entry)
		if trimmed == "" {
			continue
		}
		if _, seen := existing[trimmed]; seen {
			continue
		}
		if _, err := fmt.Fprintf(file, "- %s\n", trimmed); err != nil {
			return fmt.Errorf("append memory file %s: %w", path, err)
		}
		existing[trimmed] = struct{}{}
	}

	return nil
}
