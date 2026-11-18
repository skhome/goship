package step

import (
	"context"
	"path/filepath"

	"github.com/spf13/afero"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/plugin"
)

// CleanStep optionally cleans the distribution directory from previous pipeline runs to ensure a clean run.
type CleanStep struct {
	fs      afero.Fs
	distDir string
}

// NewCleanStep implements [ProviderFunc].
func NewCleanStep(cfg *config.Config, settings *cli.EnvSettings, _ []plugin.Interface) Step {
	return &CleanStep{
		fs:      afero.NewOsFs(),
		distDir: resolveDistDir(settings.WorkspaceDir, cfg.DistDir),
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
func (s *CleanStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	if s.distDir == "" {
		return nil
	}

	return s.fs.RemoveAll(s.distDir)
}
