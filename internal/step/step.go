package step

import (
	"context"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

type Step interface {
	Execute(ctx context.Context) error
}

type ProviderFunc func(settings cli.Settings, plugins []plugin.Interface, ctx *PipelineContext) Step
