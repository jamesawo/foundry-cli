package sync

import (
	"context"
	"fmt"

	"foundry-memory/internal/filesystem"
	"foundry-memory/internal/models"
	"foundry-memory/internal/providers"
)

type Discovery interface {
	DiscoverCaptureFiles(projectCaptureOverride string) ([]models.CaptureFile, error)
}

type MemoryWriter interface {
	Write(memoryDir string, result models.ClassificationResult) error
}

type Service struct {
	discovery Discovery
	provider  providers.Provider
	writer    MemoryWriter
	finalizer filesystem.CaptureFinalizer
}

func NewService(discovery Discovery, provider providers.Provider, writer MemoryWriter, finalizer filesystem.CaptureFinalizer) *Service {
	return &Service{
		discovery: discovery,
		provider:  provider,
		writer:    writer,
		finalizer: finalizer,
	}
}

func (s *Service) Run(ctx context.Context, projectCaptureOverride string) (models.SyncSummary, error) {
	captures, err := s.discovery.DiscoverCaptureFiles(projectCaptureOverride)
	if err != nil {
		return models.SyncSummary{}, err
	}

	var summary models.SyncSummary

	for _, capture := range captures {
		result, err := s.provider.Classify(ctx, capture.Content)
		if err != nil {
			return models.SyncSummary{}, fmt.Errorf("classify %s capture %s: %w", capture.Kind, capture.CapturePath, err)
		}

		if err := s.writer.Write(capture.MemoryDir, result); err != nil {
			return models.SyncSummary{}, fmt.Errorf("write memory for %s: %w", capture.CapturePath, err)
		}

		archivedPath, err := s.finalizer.Finalize(capture.CapturePath)
		if err != nil {
			return models.SyncSummary{}, fmt.Errorf("finalize capture %s: %w", capture.CapturePath, err)
		}

		switch capture.Kind {
		case models.CaptureKindAgent:
			summary.AgentsProcessed++
		case models.CaptureKindProject:
			summary.ProjectsProcessed++
		}

		summary.SemanticEntries += len(result.Semantic)
		summary.EpisodicEntries += len(result.Episodic)
		summary.ProceduralEntries += len(result.Procedural)
		summary.ArchivedCaptures = append(summary.ArchivedCaptures, archivedPath)
	}

	return summary, nil
}
