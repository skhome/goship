package step_test

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/step"
)

func TestMetadataStep(t *testing.T) {
	tests := []struct {
		name        string
		version     *protocol.VersionData
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, pipelineContext *step.PipelineContext, fs afero.Fs)
	}{
		{
			name: "canceled context",
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, context.Canceled)
			},
			checkResult: func(t *testing.T, pipelineContext *step.PipelineContext, fs afero.Fs) {
				exists, err := afero.Exists(fs, pipelineContext.DistDir)
				require.NoError(t, err)
				require.False(t, exists, "a canceled step must not write the metadata file")
				assert.Empty(t, pipelineContext.Artifacts, "a canceled step must not register artifacts")
			},
		},
		{
			name: "no version data produces minimal metadata",
			checkResult: func(t *testing.T, pipelineContext *step.PipelineContext, fs afero.Fs) {
				meta := readMetadataFile(t, fs, pipelineContext)
				assert.Equal(t, "testproject", meta.ProjectName)
				assert.Empty(t, meta.Version, "an undetected version must be omitted")
				assert.Empty(t, meta.Branch, "an undetected branch must be omitted")
				assert.Empty(t, meta.Tag, "an undetected tag must be omitted")
				assert.Empty(t, meta.Commit, "an undetected commit must be omitted")
				assert.False(t, meta.Dirty, "an undetected worktree state must be omitted")
				assert.NotEmpty(t, meta.Date, "the build timestamp must be recorded")
				assertArtifacts(t, pipelineContext)
			},
		},
		{
			name: "full version data",
			version: &protocol.VersionData{
				CurrentVersion:  "v1.2.3",
				PreviousVersion: "v1.2.2",
				Branch:          "main",
				Tag:             "v1.2.3",
				Commit:          "0123456789abcdef",
				Dirty:           true,
			},
			checkResult: func(t *testing.T, pipelineContext *step.PipelineContext, fs afero.Fs) {
				meta := readMetadataFile(t, fs, pipelineContext)
				assert.Equal(t, "testproject", meta.ProjectName)
				assert.Equal(t, "v1.2.3", meta.Version)
				assert.Equal(t, "main", meta.Branch)
				assert.Equal(t, "v1.2.3", meta.Tag)
				assert.Equal(t, "0123456789abcdef", meta.Commit)
				assert.True(t, meta.Dirty)
				assert.NotEmpty(t, meta.Date)
				_, err := time.Parse(time.RFC3339, meta.Date)
				require.NoError(t, err, "the build timestamp must be RFC3339")
				assertArtifacts(t, pipelineContext)
			},
		},
		{
			name: "non semver version",
			version: &protocol.VersionData{
				CurrentVersion: "not-a-version",
				Commit:         "abc123",
			},
			checkResult: func(t *testing.T, pipelineContext *step.PipelineContext, fs afero.Fs) {
				meta := readMetadataFile(t, fs, pipelineContext)
				assert.Equal(t, "not-a-version", meta.Version)
				assert.Equal(t, "abc123", meta.Commit)
				assertArtifacts(t, pipelineContext)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare environment
			ctx, cancel := context.WithCancel(context.Background())
			if tt.name == "canceled context" {
				cancel()
			}
			defer cancel()

			fs := afero.NewMemMapFs()
			settings := &cli.EnvSettings{Fs: fs, Workspace: "/workspace", Config: &config.Config{}}
			require.NoError(t, settings.Initialize(new(bytes.Buffer)))

			// create the metadata step
			pipelineContext := step.NewPipelineContext()
			pipelineContext.ProjectName = "testproject"
			pipelineContext.DistDir = "/workspace/dist"
			pipelineContext.Version = tt.version
			stepInstance := step.NewMetadataStep(settings, nil, pipelineContext)

			// execute step
			err := stepInstance.Execute(ctx)

			// verify error
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err, "the metadata step must succeed")
			}

			// check result
			if tt.checkResult != nil {
				tt.checkResult(t, pipelineContext, fs)
			}
		})
	}
}

func assertArtifacts(t *testing.T, pipelineContext *step.PipelineContext) {
	t.Helper()
	want := []protocol.Artifact{{
		Name: step.MetadataFileName,
		Path: pipelineContext.DistDir + "/" + step.MetadataFileName,
		Type: protocol.ArtifactTypeMetadata,
	}}
	assert.Equal(t, want, pipelineContext.Artifacts)
}

func readMetadataFile(t *testing.T, fs afero.Fs, pipelineContext *step.PipelineContext) step.MetadataFile {
	t.Helper()

	path := pipelineContext.DistDir + "/" + step.MetadataFileName
	data, err := afero.ReadFile(fs, path)
	require.NoError(t, err, "the metadata file must exist")

	var meta step.MetadataFile
	require.NoError(t, json.Unmarshal(data, &meta), "the metadata file must contain valid JSON")
	return meta
}
