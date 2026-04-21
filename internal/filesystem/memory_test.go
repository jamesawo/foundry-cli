package filesystem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"foundry-memory/internal/models"
)

func TestMemoryWriterDeduplicatesEntries(t *testing.T) {
	memoryDir := t.TempDir()
	writer := NewMemoryWriter()

	result := models.ClassificationResult{
		Semantic:   []string{"prefers concise output", "prefers concise output"},
		Episodic:   []string{"released version one"},
		Procedural: []string{"archive captures after successful sync"},
	}

	if err := writer.Write(memoryDir, result); err != nil {
		t.Fatal(err)
	}
	if err := writer.Write(memoryDir, result); err != nil {
		t.Fatal(err)
	}

	semantic, err := os.ReadFile(filepath.Join(memoryDir, "semantic.md"))
	if err != nil {
		t.Fatal(err)
	}

	content := strings.TrimSpace(string(semantic))
	if content != "- prefers concise output" {
		t.Fatalf("unexpected semantic content: %q", content)
	}
}
