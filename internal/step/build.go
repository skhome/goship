package step

import (
	"context"
	"log/slog"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewBuildStep

// BuildStep builds the project artifacts by invoking the pipeline plugins.
type BuildStep struct {
	log *slog.Logger
}

// NewBuildStep implements [ProviderFunc].
func NewBuildStep(settings cli.Settings, _ []plugin.Interface, _ *PipelineContext) Step {
	return &BuildStep{
		log: settings.Logger(),
	}
}

// Execute is a placeholder that will eventually invoke the plugins to build the artifacts.
func (s *BuildStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "building artifacts")
	return nil
}
