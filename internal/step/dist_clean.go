package step

import (
	"context"
	"log/slog"
	"path/filepath"

	"github.com/spf13/afero"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewDistCleanStep

// DistCleanStep optionally cleans the distribution directory from previous pipeline runs to ensure a clean run.
type DistCleanStep struct {
	log     *slog.Logger
	fs      afero.Fs
	distDir string
}

// NewDistCleanStep implements [ProviderFunc].
func NewDistCleanStep(settings cli.Settings, _ []plugin.Interface, _ *PipelineContext) Step {
	return &DistCleanStep{
		log:     settings.Logger(),
		fs:      settings.Filesystem(),
		distDir: resolveDistDir(settings.Workspace(), settings.Config().DistDir),
	}
}

// resolveDistDir locates the distribution directory within the workspace if it is not an absolute path.
func resolveDistDir(workspaceDir, distDir string) string {
	if filepath.IsAbs(distDir) {
		return distDir
	}
	return filepath.Join(workspaceDir, distDir)
}

// Execute removes the distribution directory if it exists, ensuring a clean state for the next pipeline run.
func (s *DistCleanStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "cleaning distribution directory", slog.String("dir", s.distDir))
	return s.fs.RemoveAll(s.distDir)
}
