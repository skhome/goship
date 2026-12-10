package step_test

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/step"
)

type TestDoubleBuildProvider struct {
	NameFn              func() string
	IsBuildProviderFn   func() bool
	IsBuildProviderCall bool
	BuildFn             func(ctx context.Context, params *protocol.BuildParams) (*protocol.BuildResult, error)
	BuildCall           bool
	BuildParams         *protocol.BuildParams
}

var _ step.BuildProvider = (*TestDoubleBuildProvider)(nil)

func (p *TestDoubleBuildProvider) Name() string {
	if p.NameFn != nil {
		return p.NameFn()
	}
	return "default"
}

func (p *TestDoubleBuildProvider) IsBuildProvider() bool {
	p.IsBuildProviderCall = true
	if p.IsBuildProviderFn != nil {
		return p.IsBuildProviderFn()
	}
	return false
}

func (p *TestDoubleBuildProvider) Build(ctx context.Context, params *protocol.BuildParams) (*protocol.BuildResult, error) {
	p.BuildCall = true
	p.BuildParams = params
	if p.BuildFn != nil {
		return p.BuildFn(ctx, params)
	}
	return &protocol.BuildResult{}, nil
}

var errBuildProviderFailed = errors.New("build provider failed")

func TestBuildStep(t *testing.T) {
	tests := []struct {
		name            string
		plugins         []*TestDoubleBuildProvider
		setup           func(settings *cli.EnvSettings, cancel context.CancelFunc)
		withVersionData bool
		checkError      func(t *testing.T, err error)
		checkResult     func(t *testing.T, plugins []*TestDoubleBuildProvider, pipelineContext *step.PipelineContext)
	}{
		{
			name: "canceled context",
			setup: func(_ *cli.EnvSettings, cancel context.CancelFunc) {
				cancel()
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, context.Canceled, "a canceled context must abort the build step")
			},
		},
		{
			name: "no build providers",
			checkResult: func(t *testing.T, _ []*TestDoubleBuildProvider, pipelineContext *step.PipelineContext) {
				assert.Empty(t, pipelineContext.Artifacts, "no build providers must not register artifacts")
			},
		},
		{
			name: "plugin does not provide the build capability",
			plugins: []*TestDoubleBuildProvider{
				{IsBuildProviderFn: func() bool { return false }},
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleBuildProvider, pipelineContext *step.PipelineContext) {
				require.True(t, plugins[0].IsBuildProviderCall, "capability of the non-building plugin must be checked")
				assert.Empty(t, pipelineContext.Artifacts, "a non-building plugin must not register artifacts")
			},
		},
		{
			name: "plugin provides the build capability",
			plugins: []*TestDoubleBuildProvider{
				{IsBuildProviderFn: func() bool { return true }, BuildFn: func(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
					return &protocol.BuildResult{Artifacts: []protocol.Artifact{{Name: "artifact"}}}, nil
				}},
				{IsBuildProviderFn: func() bool { return false }},
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleBuildProvider, pipelineContext *step.PipelineContext) {
				require.True(t, plugins[0].IsBuildProviderCall, "capability of the building plugin must be checked")
				require.True(t, plugins[1].IsBuildProviderCall, "capability of the non-building plugin must be checked")
				require.True(t, plugins[0].BuildCall, "build must be called on the building plugin")
				require.False(t, plugins[1].BuildCall, "build must not be called on a non-building plugin")
				require.NotNil(t, plugins[0].BuildParams, "build must receive its parameters")
				assert.Equal(t, "dist/", plugins[0].BuildParams.DistDir, "the dist dir from the pipeline context must be forwarded to the plugin")
				assert.Equal(t, 0, plugins[0].BuildParams.Parallelism, "an unset parallelism must arrive as zero")
				assert.Empty(t, plugins[0].BuildParams.Template.Version, "an undetected version must arrive as empty")
				assert.Equal(t, []protocol.Artifact{{Name: "artifact"}}, pipelineContext.Artifacts, "build artifacts must be registered in the pipeline context")
			},
		},
		{
			name: "parallelism is forwarded from the pipeline context",
			plugins: []*TestDoubleBuildProvider{
				{IsBuildProviderFn: func() bool { return true }, BuildFn: func(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
					return &protocol.BuildResult{Artifacts: []protocol.Artifact{{Name: "artifact"}}}, nil
				}},
			},
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.Parallelism = 4
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleBuildProvider, pipelineContext *step.PipelineContext) {
				require.NotNil(t, plugins[0].BuildParams, "build must receive its parameters")
				assert.Equal(t, 4, plugins[0].BuildParams.Parallelism, "the parallelism from the pipeline context must be forwarded to the plugin")
				assert.Equal(t, []protocol.Artifact{{Name: "artifact"}}, pipelineContext.Artifacts, "build artifacts must be registered in the pipeline context")
			},
		},
		{
			name: "version data is forwarded from the pipeline context",
			plugins: []*TestDoubleBuildProvider{
				{IsBuildProviderFn: func() bool { return true }, BuildFn: func(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
					return &protocol.BuildResult{Artifacts: []protocol.Artifact{{Name: "artifact"}}}, nil
				}},
			},
			withVersionData: true,
			checkResult: func(t *testing.T, plugins []*TestDoubleBuildProvider, pipelineContext *step.PipelineContext) {
				require.NotNil(t, plugins[0].BuildParams, "build must receive its parameters")
				assert.Equal(t, "v1.2.3", plugins[0].BuildParams.Template.Version, "the version data from the pipeline context must be forwarded to the plugin")
				assert.Equal(t, "abc123", plugins[0].BuildParams.Template.FullCommit, "the commit from the pipeline context must be forwarded to the plugin")
				assert.Equal(t, []protocol.Artifact{{Name: "artifact"}}, pipelineContext.Artifacts, "build artifacts must be registered in the pipeline context")
			},
		},
		{
			name: "build provider error fails the step",
			plugins: []*TestDoubleBuildProvider{
				{IsBuildProviderFn: func() bool { return true }, BuildFn: func(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
					return nil, errBuildProviderFailed
				}},
			},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorIs(t, err, errBuildProviderFailed)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare environment
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			fs := afero.NewMemMapFs()
			settings := &cli.EnvSettings{Fs: fs, Config: &config.Config{}}
			if tt.setup != nil {
				tt.setup(settings, cancel)
			}
			out := new(bytes.Buffer)
			require.NoError(t, settings.Initialize(out))

			// create the build step
			pipelineContext := step.NewPipelineContext()
			pipelineContext.DistDir = "dist/"
			pipelineContext.Parallelism = settings.Parallelism
			if tt.withVersionData {
				pipelineContext.Version = &protocol.VersionData{
					CurrentVersion: "v1.2.3",
					Commit:         "abc123",
				}
				pipelineContext.TemplateModel.Version = "v1.2.3"
				pipelineContext.TemplateModel.FullCommit = "abc123"
			}
			var plugins []any
			for _, p := range tt.plugins {
				plugins = append(plugins, p)
			}
			stepInstance := step.NewBuildStep(settings, plugins, pipelineContext)

			// execute step
			err := stepInstance.Execute(ctx)

			// verify error
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err, "the build step must succeed")
			}

			// check result
			if tt.checkResult != nil {
				tt.checkResult(t, tt.plugins, pipelineContext)
			}
		})
	}
}
