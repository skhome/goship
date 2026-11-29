package step

import (
	"context"
	"log/slog"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewCheckWorkspaceStep

// CheckWorkspaceStep checks the local repository worktree state, e.g. that a git tree is not dirty.
type CheckWorkspaceStep struct {
	log *slog.Logger
}

// NewCheckWorkspaceStep implements [ProviderFunc].
func NewCheckWorkspaceStep(settings cli.Settings, _ []plugin.Interface, _ *PipelineContext) Step {
	return &CheckWorkspaceStep{
		log: settings.Logger(),
	}
}

// Execute is a placeholder that will eventually verify the state of the local repository worktree.
func (s *CheckWorkspaceStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "checking repository worktree state")
	return nil
}
