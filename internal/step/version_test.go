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

var (
	errPluginCrashed = errors.New("plugin crashed")
	errUnsupported   = errors.New("unsupported")
)

type TestDoubleVersionProvider struct {
	NameFn              func() string
	IsVersionProviderFn func() bool
	VersionFn           func(ctx context.Context) (*protocol.VersionResult, error)
	VersionCalled       bool
}

func (p *TestDoubleVersionProvider) Name() string {
	if p.NameFn != nil {
		return p.NameFn()
	}
	return "default"
}

func (p *TestDoubleVersionProvider) IsVersionProvider() bool {
	if p.IsVersionProviderFn != nil {
		return p.IsVersionProviderFn()
	}
	return false
}

func (p *TestDoubleVersionProvider) Version(ctx context.Context) (*protocol.VersionResult, error) {
	p.VersionCalled = true
	if p.VersionFn != nil {
		return p.VersionFn(ctx)
	}
	return nil, errUnsupported
}

func TestDetectVersionStep(t *testing.T) {
	tests := []struct {
		name        string
		plugins     []*TestDoubleVersionProvider
		setup       func(settings *cli.EnvSettings, cancel context.CancelFunc)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, plugins []*TestDoubleVersionProvider, context *step.PipelineContext)
	}{
		{
			name: "canceled context",
			setup: func(_ *cli.EnvSettings, cancel context.CancelFunc) {
				cancel()
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, context.Canceled)
			},
		},
		{
			name: "no version available",
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, step.ErrNoVersionDetected)
			},
		},
		{
			name: "no version available, but snapshot",
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.Snapshot = true
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				assert.Empty(t, context.Version.CurrentVersion)
			},
		},
		{
			name: "settings versions only",
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.CurrentVersion = "v1.1.0"
				settings.PreviousVersion = "v1.0.0"
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				require.NotNil(t, context.Version)
				assert.Equal(t, "v1.1.0", context.Version.CurrentVersion)
				assert.Equal(t, "v1.0.0", context.Version.PreviousVersion)
				assert.Equal(t, "v1.1.0", context.TemplateModel.Version)
				assert.Equal(t, "v1.0.0", context.TemplateModel.PreviousTag)
				assert.Equal(t, 1, context.TemplateModel.Major)
				assert.Equal(t, 1, context.TemplateModel.Minor)
				assert.Equal(t, 0, context.TemplateModel.Patch)
				assert.Equal(t, "1.1.0", context.TemplateModel.RawVersion)
				assert.True(t, context.TemplateModel.IsRelease)
			},
		},
		{
			name: "non-semver version leaves the semver fields empty",
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.CurrentVersion = "nightly"
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				assert.Equal(t, "nightly", context.TemplateModel.Version)
				assert.Zero(t, context.TemplateModel.Major)
				assert.Empty(t, context.TemplateModel.RawVersion)
				assert.True(t, context.TemplateModel.IsRelease)
			},
		},
		{
			name: "git data is added to the template model",
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.CurrentVersion = "v2.1.0"
			},
			plugins: []*TestDoubleVersionProvider{
				{
					IsVersionProviderFn: func() bool { return true },
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return &protocol.VersionResult{
							// nolint:modernize // govet composites requires keyed embedded fields
							VersionData: protocol.VersionData{
								CurrentVersion:  "v2.1.0",
								PreviousVersion: "v2.0.0",
								Branch:          "main",
								Tag:             "v2.1.0",
								Commit:          "a563c5b78d9e0f1a2b3c4d5e6f708192a3b4c5d6",
								Committer:       &protocol.Identity{Name: "Committer", Email: "committer@example.com", When: "2026-12-08T19:00:00Z"},
								Dirty:           true,
							},
						}, nil
					},
				},
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				model := context.TemplateModel
				assert.Equal(t, "main", model.Branch)
				assert.Equal(t, "v2.1.0", model.Tag)
				assert.Equal(t, "a563c5b78d9e0f1a2b3c4d5e6f708192a3b4c5d6", model.FullCommit)
				assert.Equal(t, "a563c5b", model.ShortCommit)
				assert.Equal(t, "Committer", model.Committer.Name)
				assert.Equal(t, "dirty", model.WorktreeState)
				assert.True(t, model.IsWorktreeDirty)
				assert.False(t, model.IsWorktreeClean)
				assert.Equal(t, 2, model.Major)
				assert.Equal(t, 1, model.Minor)
				assert.Equal(t, 0, model.Patch)
				assert.Equal(t, "2.1.0", model.RawVersion)
			},
		},
		{
			name: "current version precedence",
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.CurrentVersion = "v1.1.0"
			},
			plugins: []*TestDoubleVersionProvider{
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return &protocol.VersionResult{CurrentVersion: "v2.1.0", PreviousVersion: "v2.0.0"}, nil
					},
				},
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				require.NotNil(t, context.Version)
				assert.Equal(t, "v1.1.0", context.Version.CurrentVersion)
				assert.Equal(t, "v2.0.0", context.Version.PreviousVersion)
			},
		},
		{
			name: "previous version precedence",
			setup: func(settings *cli.EnvSettings, _ context.CancelFunc) {
				settings.PreviousVersion = "v1.0.0"
			},
			plugins: []*TestDoubleVersionProvider{
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return &protocol.VersionResult{CurrentVersion: "v2.1.0", PreviousVersion: "v2.0.0"}, nil
					},
				},
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				require.NotNil(t, context.Version)
				assert.Equal(t, "v2.1.0", context.Version.CurrentVersion)
				assert.Equal(t, "v1.0.0", context.Version.PreviousVersion)
			},
		},
		{
			name: "skip non version plugin",
			plugins: []*TestDoubleVersionProvider{
				{
					IsVersionProviderFn: func() bool {
						return false
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return nil, errUnsupported
					},
				},
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return &protocol.VersionResult{CurrentVersion: "v2.1.0", PreviousVersion: "v2.0.0"}, nil
					},
				},
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				require.NotNil(t, context.Version)
				assert.Equal(t, "v2.1.0", context.Version.CurrentVersion)
				assert.Equal(t, "v2.0.0", context.Version.PreviousVersion)
			},
		},
		{
			name: "next after error",
			plugins: []*TestDoubleVersionProvider{
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return nil, errPluginCrashed
					},
				},
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return &protocol.VersionResult{CurrentVersion: "v2.1.0", PreviousVersion: "v2.0.0"}, nil
					},
				},
			},
			checkResult: func(t *testing.T, _ []*TestDoubleVersionProvider, context *step.PipelineContext) {
				require.NotNil(t, context.Version)
				assert.Equal(t, "v2.1.0", context.Version.CurrentVersion)
				assert.Equal(t, "v2.0.0", context.Version.PreviousVersion)
			},
		},
		{
			name: "stop after successful version",
			plugins: []*TestDoubleVersionProvider{
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return &protocol.VersionResult{CurrentVersion: "v2.1.0", PreviousVersion: "v2.0.0"}, nil
					},
				},
				{
					IsVersionProviderFn: func() bool {
						return true
					},
					VersionFn: func(_ context.Context) (*protocol.VersionResult, error) {
						return nil, errPluginCrashed
					},
				},
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleVersionProvider, context *step.PipelineContext) {
				require.NotNil(t, context.Version)
				assert.Equal(t, "v2.1.0", context.Version.CurrentVersion)
				assert.Equal(t, "v2.0.0", context.Version.PreviousVersion)
				assert.True(t, plugins[0].VersionCalled)
				assert.False(t, plugins[1].VersionCalled)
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

			// create the version step
			pipelineContext := step.NewPipelineContext()
			var plugins []any
			for _, p := range tt.plugins {
				plugins = append(plugins, p)
			}
			stepInstance := step.NewDetectVersionStep(settings, plugins, pipelineContext)

			// execute step
			err := stepInstance.Execute(ctx)

			// verify error
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}

			// check result
			if tt.checkResult != nil {
				tt.checkResult(t, tt.plugins, pipelineContext)
			}
		})
	}
}
