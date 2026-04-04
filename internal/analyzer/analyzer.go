package analyzer

import (
	"context"

	"github.com/dblore/whap/internal/model"
)

type Analyzer interface {
	Analyze(ctx context.Context, chunk model.LogChunk) ([]model.Finding, error)
	Name() string
}
