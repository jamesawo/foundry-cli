package providers

import (
	"context"

	"foundry-memory/internal/models"
)

type Provider interface {
	Classify(ctx context.Context, input string) (models.ClassificationResult, error)
}
