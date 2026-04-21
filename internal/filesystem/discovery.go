package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"foundry-memory/internal/models"
)

type Discovery struct {
	HomeDir string
	WorkDir string
}

func NewDiscovery(homeDir, workDir string) *Discovery {
	return &Discovery{HomeDir: homeDir, WorkDir: workDir}
}

func (d *Discovery) DiscoverCaptureFiles(projectCaptureOverride string) ([]models.CaptureFile, error) {
	var captures []models.CaptureFile

	agentCaptures, err := d.discoverAgentCaptures()
	if err != nil {
		return nil, err
	}
	captures = append(captures, agentCaptures...)

	projectCapture, err := d.discoverProjectCapture(projectCaptureOverride)
	if err != nil {
		return nil, err
	}
	if projectCapture != nil {
		captures = append(captures, *projectCapture)
	}

	return captures, nil
}

func (d *Discovery) discoverAgentCaptures() ([]models.CaptureFile, error) {
	agentsRoot := filepath.Join(d.HomeDir, ".codex", "agents")
	entries, err := os.ReadDir(agentsRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read agents directory: %w", err)
	}

	var captures []models.CaptureFile
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		agentName := entry.Name()
		capturePath := filepath.Join(agentsRoot, agentName, "capture.md")
		content, ok, err := readNonEmptyFile(capturePath)
		if err != nil {
			return nil, fmt.Errorf("read agent capture %s: %w", agentName, err)
		}
		if !ok {
			continue
		}

		captures = append(captures, models.CaptureFile{
			Kind:        models.CaptureKindAgent,
			Name:        agentName,
			CapturePath: capturePath,
			MemoryDir:   filepath.Join(agentsRoot, agentName, "memory"),
			Content:     content,
		})
	}

	return captures, nil
}

func (d *Discovery) discoverProjectCapture(projectCaptureOverride string) (*models.CaptureFile, error) {
	capturePath := projectCaptureOverride
	memoryDir := filepath.Join(d.WorkDir, ".foundry", "memory")

	if strings.TrimSpace(capturePath) == "" {
		capturePath = filepath.Join(d.WorkDir, ".foundry", "capture.md")
	} else {
		capturePath = filepath.Clean(capturePath)
		memoryDir = filepath.Join(filepath.Dir(capturePath), "memory")
	}

	content, ok, err := readNonEmptyFile(capturePath)
	if err != nil {
		return nil, fmt.Errorf("read project capture: %w", err)
	}
	if !ok {
		return nil, nil
	}

	return &models.CaptureFile{
		Kind:        models.CaptureKindProject,
		Name:        filepath.Base(d.WorkDir),
		CapturePath: capturePath,
		MemoryDir:   memoryDir,
		Content:     content,
	}, nil
}

func readNonEmptyFile(path string) (string, bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}

	content := strings.TrimSpace(string(data))
	if content == "" {
		return "", false, nil
	}

	return content, true, nil
}
