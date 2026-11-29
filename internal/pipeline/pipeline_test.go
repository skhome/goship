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

type TestDoubleLifecycle struct {
	InitializeFn       func(ctx context.Context, settings plugin.Settings) error
	InitializeCalled   bool
	InitializeSettings plugin.Settings
	ShutdownFn         func(ctx context.Context)
	ExitFn             func(ctx context.Context)
	CloseFn            func() error
	LifecycleCalls     []string
}

var _ plugin.Lifecycle = (*TestDoubleLifecycle)(nil)

func (p *TestDoubleLifecycle) Initialize(ctx context.Context, settings plugin.Settings) error {
	p.LifecycleCalls = append(p.LifecycleCalls, "Initialize")
	p.InitializeCalled = true
	p.InitializeSettings = settings
	if p.InitializeFn != nil {
		return p.InitializeFn(ctx, settings)
	}
	return nil
}

func (p *TestDoubleLifecycle) Shutdown(ctx context.Context) {
	p.LifecycleCalls = append(p.LifecycleCalls, "Shutdown")
	if p.ShutdownFn != nil {
		p.ShutdownFn(ctx)
	}
}

func (p *TestDoubleLifecycle) Exit(ctx context.Context) {
	p.LifecycleCalls = append(p.LifecycleCalls, "Exit")
	if p.ExitFn != nil {
		p.ExitFn(ctx)
	}
}

func (p *TestDoubleLifecycle) Close() error {
	p.LifecycleCalls = append(p.LifecycleCalls, "Close")
	if p.CloseFn != nil {
		return p.CloseFn()
	}
	return nil
}

func TestInitialize(t *testing.T) {
	settings := cli.New(cli.WithWorkspaceDir("/tmp/workspace"))
	tests := []struct {
		name        string
		plugins     []*TestDoubleLifecycle
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, plugins []*TestDoubleLifecycle)
	}{
		{
			name: "single plugin success",
			plugins: []*TestDoubleLifecycle{
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "single plugin fail",
			plugins: []*TestDoubleLifecycle{
				{
					InitializeFn: func(_ context.Context, _ plugin.Settings) error {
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
			plugins: []*TestDoubleLifecycle{
				{
					InitializeFn: func(_ context.Context, _ plugin.Settings) error {
						return ErrPluginInitializeFailed
					},
				},
				{
					InitializeFn: func(_ context.Context, _ plugin.Settings) error {
						return nil
					},
				},
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginInitializeFailed)
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleLifecycle) {
				require.True(t, plugins[0].InitializeCalled)
				require.False(t, plugins[1].InitializeCalled)
			},
		},
		{
			name: "workspace",
			plugins: []*TestDoubleLifecycle{
				{},
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleLifecycle) {
				require.Equal(t, settings.Workspace(), plugins[0].InitializeSettings.Workspace())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// cast test double plugins to plugin.Lifecycle
			plugins := make([]plugin.Lifecycle, len(tt.plugins))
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
	settings := cli.New()
	tests := []struct {
		name        string
		plugins     []*TestDoubleLifecycle
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, plugins []*TestDoubleLifecycle)
	}{
		{
			name: "single plugin",
			plugins: []*TestDoubleLifecycle{
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleLifecycle) {
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[0].LifecycleCalls)
			},
		},
		{
			name: "multiple plugins in order",
			plugins: []*TestDoubleLifecycle{
				{},
				{},
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, plugins []*TestDoubleLifecycle) {
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[0].LifecycleCalls)
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[1].LifecycleCalls)
			},
		},
		{
			name: "close error returned",
			plugins: []*TestDoubleLifecycle{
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
			checkResult: func(t *testing.T, plugins []*TestDoubleLifecycle) {
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[0].LifecycleCalls)
				require.Equal(t, []string{"Shutdown", "Exit", "Close"}, plugins[1].LifecycleCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// cast test double plugins to plugin.Lifecycle
			plugins := make([]plugin.Lifecycle, len(tt.plugins))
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
