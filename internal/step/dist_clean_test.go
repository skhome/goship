package step_test

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/step"
)

func TestDistCleanStep(t *testing.T) {
	workspaceDir, err := filepath.Abs("/path/to/workspace")
	require.NoError(t, err)

	checkDistDirRemoved := func(t *testing.T, fs afero.Fs) {
		exists, err := afero.Exists(fs, filepath.Join(workspaceDir, "dist", "sub", "artifact"))
		require.NoError(t, err)
		require.False(t, exists)
	}
	checkDistDirPristine := func(t *testing.T, fs afero.Fs) {
		exists, err := afero.Exists(fs, filepath.Join(workspaceDir, "dist", "sub", "artifact"))
		require.NoError(t, err)
		require.True(t, exists)
	}

	tests := []struct {
		name        string
		distDir     string
		files       map[string]string
		canceled    bool
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, fs afero.Fs)
	}{
		{
			name:        "removes existing relative dist directory",
			distDir:     "dist",
			files:       map[string]string{"dist/sub/artifact": "data"},
			checkResult: checkDistDirRemoved,
		},
		{
			name:        "removes existing absolute dist directory",
			distDir:     filepath.Join(workspaceDir, "dist"),
			files:       map[string]string{"dist/sub/artifact": "data"},
			checkResult: checkDistDirRemoved,
		},
		{
			name:    "non-existent dist directory is a no-op",
			distDir: "dist",
		},
		{
			name:     "canceled context",
			distDir:  "dist",
			files:    map[string]string{"dist/sub/artifact": "data"},
			canceled: true,
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, context.Canceled)
			},
			checkResult: checkDistDirPristine,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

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

			// prepare environment
			cfg := &config.Config{DistDir: tt.distDir}
			settings := &cli.EnvSettings{
				Fs:        fs,
				Workspace: workspaceDir,
				Config:    cfg,
			}
			require.NoError(t, settings.Initialize(new(bytes.Buffer)))

			// create clean step
			s := step.NewDistCleanStep(settings, nil, step.NewPipelineContext())

			// prepare context
			ctx := t.Context()
			if tt.canceled {
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(t.Context())
				cancel()
			}

			err := s.Execute(ctx)
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, fs)
			}
		})
	}
}
