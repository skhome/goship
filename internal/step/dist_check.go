package step

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"

	"github.com/spf13/afero"

	"github.com/skhome/goship/internal/cli"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewDistCheckStep

var (
	// ErrDistPathNotADirectory is returned when the configured distribution path exists but is not a directory.
	ErrDistPathNotADirectory = errors.New("distribution path is not a directory")
	// ErrDistDirNotEmpty is returned when the distribution directory is not empty.
	ErrDistDirNotEmpty = errors.New("distribution directory is not empty")
)

// DistCheckStep ensures the distribution directory exists and is empty, ready for the build to place artifacts in.
type DistCheckStep struct {
	log      *slog.Logger
	fs       afero.Fs
	distDir  string
	snapshot bool
	context  *PipelineContext
}

// NewDistCheckStep implements [ProviderFunc].
func NewDistCheckStep(settings *cli.EnvSettings, _ []any, pipelineContext *PipelineContext) Step {
	return &DistCheckStep{
		log:      settings.Logger().With(slog.String("step", "dist")),
		fs:       settings.Fs,
		snapshot: settings.Snapshot,
		distDir:  resolveDistDir(settings.Workspace, settings.Config.DistDir),
		context:  pipelineContext,
	}
}

// Execute creates the distribution directory if it is missing and fails if it is not an empty directory.
// On success it stores the resolved, validated, absolute distribution path in the pipeline context.
func (s *DistCheckStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	distDir, err := filepath.Abs(s.distDir)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path for distribution directory %q: %w", s.distDir, err)
	}

	exists, err := afero.Exists(s.fs, distDir)
	if err != nil {
		return fmt.Errorf("failed to check distribution directory %q: %w", distDir, err)
	}
	if !exists {
		s.log.InfoContext(ctx, "creating distribution directory", slog.String("dir", distDir))
		if mkdirErr := s.fs.MkdirAll(distDir, 0o755); mkdirErr != nil {
			return fmt.Errorf("failed to create distribution directory %q: %w", distDir, mkdirErr)
		}
		s.context.DistDir = distDir
		return nil
	}

	info, err := s.fs.Stat(distDir)
	if err != nil {
		return fmt.Errorf("failed to stat distribution path %q: %w", distDir, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %q", ErrDistPathNotADirectory, distDir)
	}

	entries, err := afero.ReadDir(s.fs, distDir)
	if err != nil {
		return fmt.Errorf("failed to read distribution directory %q: %w", distDir, err)
	}
	if len(entries) > 0 {
		if !s.snapshot {
			return fmt.Errorf("%w: %q", ErrDistDirNotEmpty, distDir)
		}
		s.log.WarnContext(ctx, "distribution directory is not empty")
	}

	s.context.DistDir = distDir
	return nil
}
