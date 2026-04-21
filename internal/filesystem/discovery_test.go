package filesystem

import (
	"os"
	"path/filepath"
	"testing"

	"foundry-memory/internal/models"
)

func TestDiscoverCaptureFiles(t *testing.T) {
	homeDir := t.TempDir()
	workDir := t.TempDir()

	agentDir := filepath.Join(homeDir, ".codex", "agents", "atlas")
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agentDir, "capture.md"), []byte("agent fact"), 0o644); err != nil {
		t.Fatal(err)
	}

	projectDir := filepath.Join(workDir, ".foundry")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "capture.md"), []byte("project event"), 0o644); err != nil {
		t.Fatal(err)
	}

	discovery := NewDiscovery(homeDir, workDir)
	captures, err := discovery.DiscoverCaptureFiles("")
	if err != nil {
		t.Fatal(err)
	}

	if len(captures) != 2 {
		t.Fatalf("expected 2 captures, got %d", len(captures))
	}

	if captures[0].Kind != models.CaptureKindAgent {
		t.Fatalf("expected first capture to be agent, got %s", captures[0].Kind)
	}
	if captures[1].Kind != models.CaptureKindProject {
		t.Fatalf("expected second capture to be project, got %s", captures[1].Kind)
	}
}
