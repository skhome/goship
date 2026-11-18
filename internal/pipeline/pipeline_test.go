package pipeline

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/step"
)

var (
	ErrPluginInitializeFailed = errors.New("plugin initialize failed")
	ErrPluginShutdownFailed   = errors.New("plugin shutdown failed")
)

type TestDoublePlugin struct {
	InitializeFn        func(ctx context.Context, workspace string) error
	InitializeCalled    bool
	InitializeWorkspace string
	ShutdownFn          func(ctx context.Context)
	ExitFn              func(ctx context.Context)
	CloseFn             func() error
	LifecycleCalls      []string
}

var _ plugin.Interface = (*TestDoublePlugin)(nil)

func (p *TestDoublePlugin) Initialize(ctx context.Context, workspace string) error {
	p.LifecycleCalls = append(p.LifecycleCalls, "Initialize")
	p.InitializeCalled = true
	p.InitializeWorkspace = workspace
	if p.InitializeFn != nil {
		return p.InitializeFn(ctx, workspace)
	}
	return nil
}

func (p *TestDoublePlugin) Shutdown(ctx context.Context) {
	p.LifecycleCalls = append(p.LifecycleCalls, "Shutdown")
	if p.ShutdownFn != nil {
		p.ShutdownFn(ctx)
	}
}

func (p *TestDoublePlugin) Exit(ctx context.Context) {
	p.LifecycleCalls = append(p.LifecycleCalls, "Exit")
	if p.ExitFn != nil {
		p.ExitFn(ctx)
	}
}

func (p *TestDoublePlugin) Close() error {
	p.LifecycleCalls = append(p.LifecycleCalls, "Close")
	if p.CloseFn != nil {
		return p.CloseFn()
	}
	return nil
}

func TestInitialize(t *testing.T) {
	settings := &cli.EnvSettings{
		WorkspaceDir: "/tmp/workspace",
	}
	tests := []struct {
		name        string
		plugins     []*TestDoublePlugin
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, plugins []*TestDoublePlugin)
	}{
		{
			name: "single plugin success",
			plugins: []*TestDoublePlugin{
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "single plugin fail",
			plugins: []*TestDoublePlugin{
				{
					InitializeFn: func(_ context.Context, _ string) error {
						return ErrPluginInitializeFailed
					},
				},
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginInitializeFailed)
			},
		},
		{
			name: "multiple plugin first fail",
			plugins: []*TestDoublePlugin{
				{
					InitializeFn: func(_ context.Context, _ string) error {
						return ErrPluginInitializeFailed
					},
				},
				{
					InitializeFn: func(_ context.Context, _ string) error {
						return nil
					},
				},
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginInitializeFailed)
			},
			checkResult: func(t *testing.T, plugins []*TestDoublePlugin) {
				require.True(t, plugins[0].InitializeCalled)
				require.False(t, plugins[1].InitializeCalled)
			},
		},
		{
			name: "workspace",
			plugins: []*TestDoublePlugin{
				{},
			},
			checkResult: func(t *testing.T, plugins []*TestDoublePlugin) {
				require.Equal(t, settings.WorkspaceDir, plugins[0].InitializeWorkspace)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// cast test double plugins to plugin.Interface
			plugins := make([]plugin.Interface, len(tt.plugins))
			for i, p := range tt.plugins {
				plugins[i] = p
			}

			// create pipeline with plugin test doubles
			pipeline := &Pipeline{
				settings: settings,
				plugins:  plugins,
				steps:    []step.Step{},
			}

			err := pipeline.Initialize(t.Context())

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, tt.plugins)
			}
		})
	}
}

func TestShutdown(t *testing.T) {
	settings := &cli.EnvSettings{
		WorkspaceDir: "/tmp/workspace",
	}
	tests := []struct {
		name        string
		plugins     []*TestDoublePlugin
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, plugins []*TestDoublePlugin)
	}{
		{
			name: "single plugin",
			plugins: []*TestDoublePlugin{
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, plugins []*TestDoublePlugin) {
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[0].LifecycleCalls)
			},
		},
		{
			name: "multiple plugins in order",
			plugins: []*TestDoublePlugin{
				{},
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, plugins []*TestDoublePlugin) {
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[0].LifecycleCalls)
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[1].LifecycleCalls)
			},
		},
		{
			name: "close error returned",
			plugins: []*TestDoublePlugin{
				{
					CloseFn: func() error {
						return ErrPluginShutdownFailed
					},
				},
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginShutdownFailed)
			},
			checkResult: func(t *testing.T, plugins []*TestDoublePlugin) {
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[0].LifecycleCalls)
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[1].LifecycleCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// cast test double plugins to plugin.Interface
			plugins := make([]plugin.Interface, len(tt.plugins))
			for i, p := range tt.plugins {
				plugins[i] = p
			}

			// create pipeline with plugin test doubles
			pipeline := &Pipeline{
				settings: settings,
				plugins:  plugins,
				steps:    []step.Step{},
			}

			err := pipeline.Shutdown(t.Context())

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, tt.plugins)
			}
		})
	}
}
