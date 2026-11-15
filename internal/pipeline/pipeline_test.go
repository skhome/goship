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

func TestNewPipeline(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		registerPlugins func(t *testing.T) func(t *testing.T)
		pluginConfigs   []config.PluginConfig
		checkError      func(t *testing.T, err error)
		checkResult     func(t *testing.T, p *pipeline.Pipeline)
	}{
		{
			name: "no plugins",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "single plugin success",
			registerPlugins: func(t *testing.T) func(t *testing.T) {
				require.NoError(t, plugin.Register("ok", &protocol.Handler{
					Initialize: func(_ context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
						return &protocol.InitializeResult{
							PluginInfo: &protocol.PluginInfo{Name: "ok"},
						}, nil
					},
				}))
				t.Cleanup(func() {
					_ = plugin.Unregister("ok")
				})
				return nil
			},
			pluginConfigs: []config.PluginConfig{
				{Name: "ok"},
			},
			checkResult: func(t *testing.T, p *pipeline.Pipeline) {
				require.NotNil(t, p)
				t.Cleanup(func() {
					require.NoError(t, p.Close())
				})
			},
		},
		{
			name: "first plugin initialize fails",
			registerPlugins: func(t *testing.T) func(t *testing.T) {
				require.NoError(t, plugin.Register("failing", &protocol.Handler{
					Initialize: func(_ context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
						return nil, ErrPluginInitializeFailed
					},
				}))
				t.Cleanup(func() {
					_ = plugin.Unregister("failing")
				})
				return nil
			},
			pluginConfigs: []config.PluginConfig{
				{Name: "failing"},
			},
			checkError: func(t *testing.T, err error) {
				var rpcErr *jsonrpc2.Error
				require.ErrorAs(t, err, &rpcErr)
				assert.Equal(t, int64(jsonrpc2.CodeInvalidRequest), rpcErr.Code)
				assert.Equal(t, ErrPluginInitializeFailed.Error(), rpcErr.Message)
			},
		},
		{
			name: "second plugin initialize fails",
			registerPlugins: func(t *testing.T) func(t *testing.T) {
				var firstCtx, secondCtx context.Context
				var shutdownCalled bool
				require.NoError(t, plugin.Register("conn-ok", &protocol.Handler{
					Initialize: func(ctx context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
						firstCtx = ctx //nolint:fatcontext // deliberate: capture conn context to observe closure
						return &protocol.InitializeResult{}, nil
					},
					Shutdown: func(context.Context) error {
						shutdownCalled = true
						return nil
					},
				}))
				require.NoError(t, plugin.Register("conn-failing", &protocol.Handler{
					Initialize: func(ctx context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
						secondCtx = ctx //nolint:fatcontext // deliberate: capture conn context to observe closure
						return nil, ErrPluginInitializeFailed
					},
				}))
				t.Cleanup(func() {
					_ = plugin.Unregister("conn-ok")
					_ = plugin.Unregister("conn-failing")
				})
				return func(t *testing.T) {
					require.True(t, shutdownCalled, "shutdown was not sent to the initialized plugin")
					verify := func(name string, ctx context.Context) {
						t.Helper()
						require.NotNilf(t, ctx, "plugin %q was not initialized", name)
						select {
						case <-ctx.Done():
						default:
							t.Errorf("plugin %q connection is not closed", name)
						}
					}
					verify("conn-ok", firstCtx)
					verify("conn-failing", secondCtx)
				}
			},
			pluginConfigs: []config.PluginConfig{
				{Name: "conn-ok"},
				{Name: "conn-failing"},
			},
			checkError: func(t *testing.T, err error) {
				var rpcErr *jsonrpc2.Error
				require.ErrorAs(t, err, &rpcErr)
				assert.Equal(t, int64(jsonrpc2.CodeInvalidRequest), rpcErr.Code)
				assert.Equal(t, ErrPluginInitializeFailed.Error(), rpcErr.Message)
			},
		},
	}

	for _, tt := range tests {
		tc := tt
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var checkInteractions func(t *testing.T)
			if tc.registerPlugins != nil {
				checkInteractions = tc.registerPlugins(t)
			}

			p, err := pipeline.New(t.Context(), &config.Config{
				Plugins: tc.pluginConfigs,
			}, cli.New(), []step.ProviderFunc{})

			if tc.checkError != nil {
				tc.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tc.checkResult != nil {
				tc.checkResult(t, p)
			}
			if checkInteractions != nil {
				checkInteractions(t)
			}
		})
	}
}
