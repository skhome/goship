package step

import (
	"context"

	"github.com/skhome/goship/internal/cli"
)

type Step interface {
	Execute(ctx context.Context) error
}

type ProviderFunc func(settings cli.Settings, plugins []any, ctx *PipelineContext) Step
