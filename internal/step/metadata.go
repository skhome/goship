package step

import (
	"context"
	"log/slog"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewMetadataStep

// MetadataStep collects and stores metadata about the pipeline run and the project being built.
type MetadataStep struct {
	log *slog.Logger
}

// NewMetadataStep implements [ProviderFunc].
func NewMetadataStep(settings cli.Settings, _ []plugin.Interface, _ *PipelineContext) Step {
	return &MetadataStep{
		log: settings.Logger(),
	}
}

// Execute is a placeholder that will eventually collect and store run metadata.
func (s *MetadataStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "collecting metadata")
	return nil
}
