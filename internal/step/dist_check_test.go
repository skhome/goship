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

func TestDistCheckStep(t *testing.T) {
	workspaceDir, err := filepath.Abs("/path/to/workspace")
	require.NoError(t, err)

	distDir := filepath.Join(workspaceDir, "dist")

	checkDirExists := func(t *testing.T, fs afero.Fs) {
		info, err := fs.Stat(distDir)
		require.NoError(t, err)
		require.True(t, info.IsDir())
	}

	checkDirEmpty := func(t *testing.T, fs afero.Fs) {
		entries, err := afero.ReadDir(fs, distDir)
		require.NoError(t, err)
		require.Empty(t, entries)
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
			name:        "creates missing relative distribution directory",
			distDir:     "dist",
			checkResult: func(t *testing.T, fs afero.Fs) { checkDirExists(t, fs) },
		},
		{
			name:        "creates missing absolute distribution directory",
			distDir:     distDir,
			checkResult: func(t *testing.T, fs afero.Fs) { checkDirExists(t, fs) },
		},
		{
			name:        "accepts existing empty distribution directory",
			distDir:     "dist",
			checkResult: func(t *testing.T, fs afero.Fs) { checkDirExists(t, fs); checkDirEmpty(t, fs) },
		},
		{
			name:    "fails when distribution directory is not empty",
			distDir: "dist",
			files:   map[string]string{"dist/sub/artifact": "data"},
			checkError: func(t *testing.T, err error) {
				require.ErrorContains(t, err, "is not empty")
			},
			checkResult: checkDirExists,
		},
		{
			name:    "fails when the distribution path is a file",
			distDir: "dist",
			files:   map[string]string{"dist": "i am a file, not a directory"},
			checkError: func(t *testing.T, err error) {
				require.ErrorContains(t, err, "is not a directory")
			},
		},
		{
			name:     "canceled context",
			distDir:  "dist",
			files:    map[string]string{"dist/sub/artifact": "data"},
			canceled: true,
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, context.Canceled)
			},
			checkResult: checkDirExists,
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

			// create check step
			s := step.NewDistCheckStep(settings, nil, step.NewPipelineContext())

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
