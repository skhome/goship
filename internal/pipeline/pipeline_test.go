package pipeline_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/pipeline"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/step"
)

var ErrPluginInitializeFailed = errors.New("plugin initialize failed")

type TestDoublePlugin struct {
	Name             string
	InitializeFn     func(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error)
	InitializeCtxs   []context.Context //nolint:containedctx // deliberate: capture context to observe closure
	InitializeParams []*protocol.InitializeParams
	ShutdownFn       func(ctx context.Context) error
	ShutdownCtxs     []context.Context //nolint:containedctx // deliberate: capture context to observe closure
}

func (p *TestDoublePlugin) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	p.InitializeCtxs = append(p.InitializeCtxs, ctx)
	p.InitializeParams = append(p.InitializeParams, params)
	if p.InitializeFn != nil {
		return p.InitializeFn(ctx, params)
	}
	return &protocol.InitializeResult{PluginInfo: &protocol.PluginInfo{Name: "plugin"}}, nil
}

func (p *TestDoublePlugin) Shutdown(ctx context.Context) error {
	p.ShutdownCtxs = append(p.ShutdownCtxs, ctx)
	if p.ShutdownFn != nil {
		return p.ShutdownFn(ctx)
	}
	return nil
}

func (p *TestDoublePlugin) Register() error {
	handler := &protocol.Handler{
		Initialize: p.Initialize,
		Shutdown:   p.Shutdown,
	}
	return plugin.Register(p.Name, handler)
}

func (p *TestDoublePlugin) Unregister() error {
	return plugin.Unregister(p.Name)
}

func TestNewPipeline(t *testing.T) {
	settings := &cli.EnvSettings{
		WorkspaceDir: "/tmp/workspace",
	}
	tests := []struct {
		name        string
		plugins     []*TestDoublePlugin
		config      *config.Config
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, p *pipeline.Pipeline, plugins []*TestDoublePlugin)
	}{
		{
			name: "no plugins",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			config: &config.Config{},
			checkResult: func(t *testing.T, p *pipeline.Pipeline, _ []*TestDoublePlugin) {
				require.NotNil(t, p)
			},
		},
		{
			name: "single plugin success",
			plugins: []*TestDoublePlugin{
				{Name: "ok"},
			},
			config: &config.Config{
				Plugins: []config.PluginConfig{
					{Name: "ok"},
				},
			},
			checkResult: func(t *testing.T, p *pipeline.Pipeline, _ []*TestDoublePlugin) {
				require.NotNil(t, p)
			},
		},
		{
			name: "first plugin initialize fail",
			plugins: []*TestDoublePlugin{
				{
					Name: "fail",
					InitializeFn: func(_ context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
						return nil, ErrPluginInitializeFailed
					},
				},
			},
			config: &config.Config{
				Plugins: []config.PluginConfig{
					{Name: "fail"},
				},
			},
			checkError: func(t *testing.T, err error) {
				var rpcErr *jsonrpc2.Error
				require.ErrorAs(t, err, &rpcErr)
				assert.Equal(t, int64(jsonrpc2.CodeInvalidRequest), rpcErr.Code)
				assert.Equal(t, ErrPluginInitializeFailed.Error(), rpcErr.Message)
			},
		},
		{
			name: "second plugin initialize fail",
			plugins: []*TestDoublePlugin{
				{
					Name: "ok",
				},
				{
					Name: "fail",
					InitializeFn: func(_ context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
						return nil, ErrPluginInitializeFailed
					},
				},
			},
			config: &config.Config{
				Plugins: []config.PluginConfig{
					{Name: "ok"},
					{Name: "fail"},
				},
			},
			checkError: func(t *testing.T, err error) {
				var rpcErr *jsonrpc2.Error
				require.ErrorAs(t, err, &rpcErr)
				assert.Equal(t, int64(jsonrpc2.CodeInvalidRequest), rpcErr.Code)
				assert.Equal(t, ErrPluginInitializeFailed.Error(), rpcErr.Message)
			},
			checkResult: func(t *testing.T, p *pipeline.Pipeline, plugins []*TestDoublePlugin) {
				require.Nil(t, p, "pipeline should not be created due to plugin initialization failure")
				// verify initialize calls
				assert.Len(t, plugins[0].InitializeCtxs, 1, "first plugin should have been initialized")
				assert.Len(t, plugins[1].InitializeCtxs, 1, "second plugin should have been initialized")
				// verify shutdown calls
				require.Len(t, plugins[0].ShutdownCtxs, 1, "first plugin should have been shutdown")
				assert.Len(t, plugins[1].ShutdownCtxs, 0, "second plugin should not have been shutdown")
				// verify that the first plugin's context is canceled
				select {
				case <-plugins[0].ShutdownCtxs[0].Done():
					// context is canceled as expected
				default:
					t.Errorf("plugin %q context should be canceled", plugins[0].Name)
				}
			},
		},
		{
			name: "initialize with workspace dir",
			plugins: []*TestDoublePlugin{
				{Name: "hostinfo"},
			},
			config: &config.Config{
				Plugins: []config.PluginConfig{
					{Name: "hostinfo"},
				},
			},
			checkResult: func(t *testing.T, p *pipeline.Pipeline, plugins []*TestDoublePlugin) {
				require.NotNil(t, p)
				require.Len(t, plugins[0].InitializeParams, 1)
				assert.Equal(t, settings.WorkspaceDir, plugins[0].InitializeParams[0].WorkspacePath)
			},
		},
		{
			name: "initialize with extra config",
			plugins: []*TestDoublePlugin{
				{Name: "ok"},
			},
			config: &config.Config{
				Plugins: []config.PluginConfig{
					{Name: "ok", Extra: map[string]any{"id": "goship"}},
				},
			},
			checkResult: func(t *testing.T, p *pipeline.Pipeline, plugins []*TestDoublePlugin) {
				require.NotNil(t, p)
				require.Len(t, plugins[0].InitializeParams, 1)
				assert.Equal(t, map[string]any{"id": "goship"}, plugins[0].InitializeParams[0].Config)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// register plugins
			for _, p := range tt.plugins {
				require.NoError(t, p.Register())
				t.Cleanup(func() {
					require.NoError(t, p.Unregister())
				})
			}

			// create new pipeline
			p, err := pipeline.New(t.Context(), tt.config, settings, []step.ProviderFunc{})

			// register cleanup to close the pipeline and its plugin connections
			// regardless if tests pass or fail, to avoid resource leaks
			t.Cleanup(func() {
				if p == nil {
					return
				}
				closerErr := p.Close()
				if closerErr != nil && errors.Is(closerErr, jsonrpc2.ErrClosed) {
					return
				}
				require.NoError(t, closerErr)
			})

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, p, tt.plugins)
			}
		})
	}
}
