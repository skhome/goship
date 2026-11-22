package step

import (
	"context"
	"log/slog"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewDetectVersionStep

// DetectVersionStep detects the current and previous version of the project and parses them into semver format.
type DetectVersionStep struct {
	log *slog.Logger
}

// NewDetectVersionStep implements [ProviderFunc].
func NewDetectVersionStep(settings *cli.EnvSettings, _ []plugin.Interface) Step {
	return &DetectVersionStep{
		log: settings.Logger(),
	}
}

// Execute is a placeholder that will eventually detect and parse the current and previous versions into semver.
func (s *DetectVersionStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "detecting current and previous version")
	return nil
}
