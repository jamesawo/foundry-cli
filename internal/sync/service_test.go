package sync

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"foundry-memory/internal/filesystem"
	"foundry-memory/internal/models"
)

type fakeDiscovery struct {
	captures []models.CaptureFile
}

func (f fakeDiscovery) DiscoverCaptureFiles(projectCaptureOverride string) ([]models.CaptureFile, error) {
	return f.captures, nil
}

type fakeProvider struct {
	result models.ClassificationResult
}

func (f fakeProvider) Classify(ctx context.Context, input string) (models.ClassificationResult, error) {
	return f.result, nil
}

func TestServiceRunHappyPath(t *testing.T) {
	root := t.TempDir()
	capturePath := filepath.Join(root, "capture.md")
	memoryDir := filepath.Join(root, "memory")

	if err := os.WriteFile(capturePath, []byte("rough notes"), 0o644); err != nil {
		t.Fatal(err)
	}

	service := NewService(
		fakeDiscovery{captures: []models.CaptureFile{
			{
				Kind:        models.CaptureKindProject,
				Name:        "demo",
				CapturePath: capturePath,
				MemoryDir:   memoryDir,
				Content:     "rough notes",
			},
		}},
		fakeProvider{result: models.ClassificationResult{
			Semantic:   []string{"stable fact"},
			Episodic:   []string{"project shipped"},
			Procedural: []string{"run sync after capture"},
		}},
		filesystem.NewMemoryWriter(),
		filesystem.NewRenameFinalizer(),
	)

	summary, err := service.Run(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}

	if summary.ProjectsProcessed != 1 {
		t.Fatalf("expected 1 project processed, got %d", summary.ProjectsProcessed)
	}

	if _, err := os.Stat(filepath.Join(root, "capture.processed.md")); err != nil {
		t.Fatalf("expected processed capture file: %v", err)
	}
}
