package step_test

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/step"
)

func TestDistCheckStep(t *testing.T) {
	workspaceDir, err := filepath.Abs("/path/to/workspace")
	require.NoError(t, err)

	distDir := filepath.Join(workspaceDir, "dist")

	tests := []struct {
		name        string
		distDir     string
		files       map[string]string
		setup       func(settings *cli.EnvSettings, cancel context.CancelFunc)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, fs afero.Fs, context *step.PipelineContext)
	}{
		{
			name:    "creates missing relative distribution directory",
			distDir: "dist",
			checkResult: func(t *testing.T, fs afero.Fs, context *step.PipelineContext) {
				info, err := fs.Stat(distDir)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				assert.Equal(t, distDir, context.DistDir)
			},
		},
		{
			name:    "creates missing absolute distribution directory",
			distDir: distDir,
			checkResult: func(t *testing.T, fs afero.Fs, context *step.PipelineContext) {
				info, err := fs.Stat(distDir)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				assert.Equal(t, distDir, context.DistDir)
			},
		},
		{
			name:    "accepts existing empty distribution directory",
			distDir: "dist",
			checkResult: func(t *testing.T, fs afero.Fs, context *step.PipelineContext) {
				info, err := fs.Stat(distDir)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				entries, err := afero.ReadDir(fs, distDir)
				require.NoError(t, err)
				require.Empty(t, entries)
				assert.Equal(t, distDir, context.DistDir)
			},
		},
		{
			name:    "accepts a non-empty distribution directory in snapshot mode",
			distDir: "dist",
			files:   map[string]string{"dist/sub/artifact": "data"},
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.Snapshot = true
			},
			checkResult: func(t *testing.T, fs afero.Fs, context *step.PipelineContext) {
				info, err := fs.Stat(distDir)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				assert.Equal(t, distDir, context.DistDir)
			},
		},
		{
			name:    "fails when distribution directory is not empty",
			distDir: "dist",
			files:   map[string]string{"dist/sub/artifact": "data"},
			checkError: func(t *testing.T, err error) {
				require.ErrorContains(t, err, "is not empty")
			},
			checkResult: func(t *testing.T, fs afero.Fs, context *step.PipelineContext) {
				info, err := fs.Stat(distDir)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				assert.Empty(t, context.DistDir)
			},
		},
		{
			name:    "fails when the distribution path is a file",
			distDir: "dist",
			files:   map[string]string{"dist": "i am a file, not a directory"},
			checkError: func(t *testing.T, err error) {
				require.ErrorContains(t, err, "is not a directory")
			},
			checkResult: func(t *testing.T, _ afero.Fs, context *step.PipelineContext) {
				assert.Empty(t, context.DistDir)
			},
		},
		{
			name:    "canceled context",
			distDir: "dist",
			files:   map[string]string{"dist/sub/artifact": "data"},
			setup: func(_ *cli.EnvSettings, cancel context.CancelFunc) {
				cancel()
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, context.Canceled)
			},
			checkResult: func(t *testing.T, fs afero.Fs, context *step.PipelineContext) {
				info, err := fs.Stat(distDir)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				assert.Empty(t, context.DistDir)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare environment
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			// populate the in-memory filesystem with the specified files
			fs := afero.NewMemMapFs()
			for name, content := range tt.files {
				path, err := filepath.Abs(filepath.Join(workspaceDir, name))
				require.NoError(t, err)
				file, err := fs.Create(path)
				require.NoError(t, err)
				_, err = file.WriteString(content)
				require.NoError(t, err)
				err = file.Close()
				require.NoError(t, err)
			}

			settings := &cli.EnvSettings{
				Fs:        fs,
				Workspace: workspaceDir,
				Config:    &config.Config{DistDir: tt.distDir},
			}
			if tt.setup != nil {
				tt.setup(settings, cancel)
			}
			require.NoError(t, settings.Initialize(new(bytes.Buffer)))

			// create check step
			pipelineContext := step.NewPipelineContext()
			s := step.NewDistCheckStep(settings, nil, pipelineContext)

			err := s.Execute(ctx)

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, fs, pipelineContext)
			}
		})
	}
}
