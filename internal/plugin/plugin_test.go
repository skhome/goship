package plugin

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin/client"
)

var errCall = errors.New("call failed")

type TestDoubleConnection struct {
	CallFn   func(ctx context.Context, method string, params, result any, opts ...jsonrpc2.CallOption) error
	NotifyFn func(ctx context.Context, method string, params any, opts ...jsonrpc2.CallOption) error
	CloseFn  func() error

	LifecycleCalls []string
	LastParams     any
	LastResult     any
}

var _ jsonrpc2.JSONRPC2 = (*TestDoubleConnection)(nil)

func (c *TestDoubleConnection) Call(ctx context.Context, method string, params, result any, opts ...jsonrpc2.CallOption) error {
	c.LifecycleCalls = append(c.LifecycleCalls, "call/"+method)
	c.LastParams = params
	c.LastResult = result
	if c.CallFn != nil {
		return c.CallFn(ctx, method, params, result, opts...)
	}
	return nil
}

func (c *TestDoubleConnection) Notify(ctx context.Context, method string, params any, opts ...jsonrpc2.CallOption) error {
	c.LifecycleCalls = append(c.LifecycleCalls, "notify/"+method)
	if c.NotifyFn != nil {
		return c.NotifyFn(ctx, method, params, opts...)
	}
	return nil
}

func (c *TestDoubleConnection) Close() error {
	c.LifecycleCalls = append(c.LifecycleCalls, "close")
	if c.CloseFn != nil {
		return c.CloseFn()
	}
	return nil
}

func TestPluginInitialize(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultVerbose := false
	defaultConfig := "foo"

	tests := []struct {
		name              string
		project           string
		newConn           func(t *testing.T) *TestDoubleConnection
		setupPrecondition func(t *testing.T, p *Plugin)
		checkError        func(t *testing.T, err error)
		checkResult       func(t *testing.T, p *Plugin, conn *TestDoubleConnection)
	}{
		{
			name: "initialize success",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, _ string, _, result any, _ ...jsonrpc2.CallOption) error {
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						res.Capabilities = protocol.PluginCapabilities{BuildProvider: true}
						return nil
					},
				}
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsInitialized())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize}, conn.LifecycleCalls)
				params, ok := conn.LastParams.(*protocol.InitializeParams)
				require.True(t, ok)
				assert.NotNil(t, params.ProcessID)
				assert.Equal(t, os.Getpid(), *params.ProcessID)
				assert.NotNil(t, params.HostInfo)
				assert.Equal(t, "goship", params.HostInfo.Name)
				assert.Equal(t, defaultWorkspace, params.WorkspacePath)
				assert.False(t, params.Verbose)
				assert.Equal(t, defaultConfig, params.Config)
				res, ok := conn.LastResult.(*protocol.InitializeResult)
				require.True(t, ok)
				assert.Equal(t, &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}, res.PluginInfo)
				assert.Equal(t, protocol.PluginCapabilities{BuildProvider: true}, res.Capabilities)
			},
		},
		{
			name:    "initialize forwards the project name",
			project: "myapp",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection) {
				params, ok := conn.LastParams.(*protocol.InitializeParams)
				require.True(t, ok)
				assert.Equal(t, "myapp", params.Project)
			},
		},
		{
			name:    "double initialization",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsInitialized())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize}, conn.LifecycleCalls)
			},
		},
		{
			name: "initialize after shutdown",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				p.Shutdown(t.Context())
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsInitialized())
				assert.True(t, p.IsShutdown())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "call/" + protocol.MethodShutdown}, conn.LifecycleCalls)
			},
		},
		{
			name:    "initialize after close",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Close())
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.False(t, p.IsShutdown())
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
			},
		},
		{
			name: "initialize error",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, _ string, _, _ any, _ ...jsonrpc2.CallOption) error {
						return errCall
					},
				}
			},
			checkError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, errCall)
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.False(t, p.IsInitialized())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize}, conn.LifecycleCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			conn := tt.newConn(t)
			p := newPlugin(defaultConfig, tt.project, nil, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c
			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}
			err := p.Initialize(t.Context(), defaultWorkspace, defaultVerbose)
			if tt.checkError != nil {
				tt.checkError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, p, conn)
			}
		})
	}
}

func TestPluginShutdown(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultVerbose := false
	defaultConfig := "foo"

	tests := []struct {
		name              string
		newConn           func(t *testing.T) *TestDoubleConnection
		setupPrecondition func(t *testing.T, p *Plugin)
		checkResult       func(t *testing.T, p *Plugin, conn *TestDoubleConnection)
	}{
		{
			name:    "shutdown success",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsShutdown())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "call/" + protocol.MethodShutdown}, conn.LifecycleCalls)
				assert.Nil(t, conn.LastParams)
				assert.Nil(t, conn.LastResult)
			},
		},
		{
			name:    "shutdown before initialize",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.False(t, p.IsInitialized())
				assert.False(t, p.IsShutdown())
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:    "double shutdown",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				p.Shutdown(t.Context())
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsShutdown())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "call/" + protocol.MethodShutdown}, conn.LifecycleCalls)
			},
		},
		{
			name:    "shutdown after close",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				require.NoError(t, p.Close())
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.False(t, p.IsShutdown())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "close"}, conn.LifecycleCalls)
			},
		},
		{
			name: "shutdown still applies after a call error",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, method string, _, _ any, _ ...jsonrpc2.CallOption) error {
						if method == protocol.MethodShutdown {
							return errCall
						}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsInitialized())
				assert.True(t, p.IsShutdown())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "call/" + protocol.MethodShutdown}, conn.LifecycleCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			conn := tt.newConn(t)
			p := newPlugin(defaultConfig, "", nil, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c
			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}
			p.Shutdown(t.Context())
			tt.checkResult(t, p, conn)
		})
	}
}

func TestPluginExit(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultVerbose := false
	defaultConfig := "foo"

	tests := []struct {
		name              string
		newConn           func(t *testing.T) *TestDoubleConnection
		setupPrecondition func(t *testing.T, p *Plugin)
		checkResult       func(t *testing.T, p *Plugin, conn *TestDoubleConnection)
	}{
		{
			name:    "exit success",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection) {
				assert.Equal(t, []string{"notify/" + protocol.MethodExit}, conn.LifecycleCalls)
				assert.Nil(t, conn.LastParams)
			},
		},
		{
			name:    "exit after initialize and shutdown",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				p.Shutdown(t.Context())
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.True(t, p.IsInitialized())
				assert.True(t, p.IsShutdown())
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "call/" + protocol.MethodShutdown, "notify/" + protocol.MethodExit}, conn.LifecycleCalls)
			},
		},
		{
			name:    "double exit",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				p.Exit(t.Context())
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection) {
				assert.Equal(t, []string{"notify/" + protocol.MethodExit, "notify/" + protocol.MethodExit}, conn.LifecycleCalls)
			},
		},
		{
			name:    "exit after close",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Close())
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
			},
		},
		{
			name: "exit still applies after a notify error",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					NotifyFn: func(_ context.Context, _ string, _ any, _ ...jsonrpc2.CallOption) error {
						return errCall
					},
				}
			},
			checkResult: func(t *testing.T, p *Plugin, conn *TestDoubleConnection) {
				assert.False(t, p.IsShutdown())
				assert.Equal(t, []string{"notify/" + protocol.MethodExit}, conn.LifecycleCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			conn := tt.newConn(t)
			p := newPlugin(defaultConfig, "", nil, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c
			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}
			p.Exit(t.Context())
			tt.checkResult(t, p, conn)
		})
	}
}

func TestPluginClose(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name              string
		newConn           func(t *testing.T) *TestDoubleConnection
		onClose           func() error
		setupPrecondition func(t *testing.T, p *Plugin)
		checkError        func(t *testing.T, err error)
		checkResult       func(t *testing.T, p *Plugin, conn *TestDoubleConnection, onCloseCalls int)
	}{
		{
			name:    "close success",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				assert.Zero(t, onCloseCalls)
			},
		},
		{
			name:    "close success calls onClose after closing the client",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			onClose: func() error { return nil },
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				assert.Equal(t, 1, onCloseCalls)
			},
		},
		{
			name: "client close error still calls onClose",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CloseFn: func() error { return errCall },
				}
			},
			onClose: func() error { return nil },
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, errCall)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				assert.Equal(t, 1, onCloseCalls)
			},
		},
		{
			name:    "onClose error",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			onClose: func() error { return errCall },
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, errCall)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				assert.Equal(t, 1, onCloseCalls)
			},
		},
		{
			name: "client and onClose error",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CloseFn: func() error { return errCall },
				}
			},
			onClose: func() error { return errCall },
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, errCall)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				assert.Equal(t, 1, onCloseCalls)
			},
		},
		{
			name: "plugin closed the connection itself during exit (client and onClose)",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CloseFn: func() error { return jsonrpc2.ErrClosed },
				}
			},
			onClose: func() error { return jsonrpc2.ErrClosed },
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				assert.Equal(t, 1, onCloseCalls)
			},
		},
		{
			name:    "double close",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			onClose: func() error { return nil },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Close())
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginAlreadyClosed)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				assert.Equal(t, []string{"close"}, conn.LifecycleCalls)
				// onClose was already invoked once by the successful close in the precondition.
				assert.Equal(t, 1, onCloseCalls)
			},
		},
		{
			name: "re-close after failed close",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CloseFn: func() error { return errCall },
				}
			},
			onClose: func() error { return nil },
			setupPrecondition: func(_ *testing.T, p *Plugin) {
				p.Close()
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, errCall)
			},
			checkResult: func(t *testing.T, _ *Plugin, conn *TestDoubleConnection, onCloseCalls int) {
				// A failed close does not lock isClosed, so the client and onClose are retried.
				assert.Equal(t, []string{"close", "close"}, conn.LifecycleCalls)
				assert.Equal(t, 2, onCloseCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			conn := tt.newConn(t)
			var onCloseCalls int
			var onClose func() error
			if tt.onClose != nil {
				onClose = func() error {
					onCloseCalls++
					return tt.onClose()
				}
			}
			p := newPlugin(nil, "", onClose, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c
			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}
			err := p.Close()
			if tt.checkError != nil {
				tt.checkError(t, err)
			}
			tt.checkResult(t, p, conn, onCloseCalls)
		})
	}
}

func TestPluginVersion(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultVerbose := false
	defaultConfig := "foo"

	tests := []struct {
		name              string
		newConn           func(t *testing.T) *TestDoubleConnection
		setupPrecondition func(t *testing.T, p *Plugin)
		checkError        func(t *testing.T, err error)
		checkResult       func(t *testing.T, p *Plugin, result *protocol.VersionResult, conn *TestDoubleConnection)
	}{
		{
			name: "success",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, method string, _, result any, _ ...jsonrpc2.CallOption) error {
						if method != protocol.MethodVersion {
							res, ok := result.(*protocol.InitializeResult)
							require.True(t, ok)
							res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
							return nil
						}
						res, ok := result.(*protocol.VersionResult)
						require.True(t, ok)
						res.CurrentVersion = "1.2.3"
						res.Dirty = true
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, _ *Plugin, result *protocol.VersionResult, conn *TestDoubleConnection) {
				assert.Equal(t, "1.2.3", result.CurrentVersion)
				assert.True(t, result.Dirty)
				assert.Equal(t, []string{"call/" + protocol.MethodInitialize, "call/" + protocol.MethodVersion}, conn.LifecycleCalls)
				assert.IsType(t, &protocol.VersionParams{}, conn.LastParams)
			},
		},
		{
			name: "call failure",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, method string, _, result any, _ ...jsonrpc2.CallOption) error {
						if method == protocol.MethodVersion {
							return errCall
						}
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, errCall)
			},
			checkResult: func(t *testing.T, _ *Plugin, result *protocol.VersionResult, _ *TestDoubleConnection) {
				assert.Nil(t, result)
			},
		},
		{
			name:    "uninitialized",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginNotInitialized)
			},
			checkResult: func(t *testing.T, _ *Plugin, result *protocol.VersionResult, conn *TestDoubleConnection) {
				assert.Nil(t, result)
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:    "after shutdown",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				p.Shutdown(t.Context())
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginShutdown)
			},
			checkResult: func(t *testing.T, _ *Plugin, result *protocol.VersionResult, conn *TestDoubleConnection) {
				assert.Nil(t, result)
				assert.NotContains(t, conn.LifecycleCalls, "call/"+protocol.MethodVersion)
			},
		},
		{
			name:    "after close",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Close())
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, ErrPluginAlreadyClosed)
			},
			checkResult: func(t *testing.T, _ *Plugin, result *protocol.VersionResult, conn *TestDoubleConnection) {
				assert.Nil(t, result)
				assert.NotContains(t, conn.LifecycleCalls, "call/"+protocol.MethodVersion)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn := tt.newConn(t)
			p := newPlugin(defaultConfig, "", nil, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c

			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}

			result, err := p.Version(t.Context())
			if tt.checkError != nil {
				tt.checkError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, p, result, conn)
			}
		})
	}
}

func TestPluginIsVersionProvider(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultVerbose := false
	defaultConfig := "foo"

	tests := []struct {
		name              string
		newConn           func(t *testing.T) *TestDoubleConnection
		setupPrecondition func(t *testing.T, p *Plugin)
		checkResult       func(t *testing.T, isVersionProvider bool)
	}{
		{
			name:    "uninitialized",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkResult: func(t *testing.T, isVersionProvider bool) {
				assert.False(t, isVersionProvider)
			},
		},
		{
			name: "version provider capability",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, _ string, _, result any, _ ...jsonrpc2.CallOption) error {
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						res.Capabilities = protocol.PluginCapabilities{
							VersionProvider: &protocol.VersionProvider{ProvidesVersionControlData: true},
						}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkResult: func(t *testing.T, isVersionProvider bool) {
				assert.True(t, isVersionProvider)
			},
		},
		{
			name: "no version provider capability",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, _ string, _, result any, _ ...jsonrpc2.CallOption) error {
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						res.Capabilities = protocol.PluginCapabilities{BuildProvider: true}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkResult: func(t *testing.T, isVersionProvider bool) {
				assert.False(t, isVersionProvider)
			},
		},
		{
			name:    "after shutdown",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				p.Shutdown(t.Context())
			},
			checkResult: func(t *testing.T, isVersionProvider bool) {
				assert.False(t, isVersionProvider)
			},
		},
		{
			name: "after close",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Close())
			},
			checkResult: func(t *testing.T, isVersionProvider bool) {
				assert.False(t, isVersionProvider)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn := tt.newConn(t)
			p := newPlugin(defaultConfig, "", nil, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c

			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}

			tt.checkResult(t, p.IsVersionProvider())
		})
	}
}

func TestPluginIsBuildProvider(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"
	defaultVerbose := false
	defaultConfig := "foo"

	tests := []struct {
		name              string
		newConn           func(t *testing.T) *TestDoubleConnection
		setupPrecondition func(t *testing.T, p *Plugin)
		checkResult       func(t *testing.T, isBuildProvider bool)
	}{
		{
			name:    "uninitialized",
			newConn: func(_ *testing.T) *TestDoubleConnection { return &TestDoubleConnection{} },
			checkResult: func(t *testing.T, isBuildProvider bool) {
				assert.False(t, isBuildProvider)
			},
		},
		{
			name: "build provider capability",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, _ string, _, result any, _ ...jsonrpc2.CallOption) error {
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						res.Capabilities = protocol.PluginCapabilities{
							BuildProvider: true,
						}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkResult: func(t *testing.T, isBuildProvider bool) {
				assert.True(t, isBuildProvider)
			},
		},
		{
			name: "no build provider capability",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, _ string, _, result any, _ ...jsonrpc2.CallOption) error {
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						res.Capabilities = protocol.PluginCapabilities{
							VersionProvider: &protocol.VersionProvider{ProvidesVersionControlData: true},
						}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
			},
			checkResult: func(t *testing.T, isBuildProvider bool) {
				assert.False(t, isBuildProvider)
			},
		},
		{
			name: "after shutdown",
			newConn: func(t *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{
					CallFn: func(_ context.Context, method string, _, result any, _ ...jsonrpc2.CallOption) error {
						if method != protocol.MethodInitialize {
							return nil
						}
						res, ok := result.(*protocol.InitializeResult)
						require.True(t, ok)
						res.PluginInfo = &protocol.PluginInfo{Name: "test-plugin", Version: "1.2.3"}
						res.Capabilities = protocol.PluginCapabilities{
							BuildProvider: true,
						}
						return nil
					},
				}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Initialize(t.Context(), defaultWorkspace, defaultVerbose))
				p.Shutdown(t.Context())
			},
			checkResult: func(t *testing.T, isBuildProvider bool) {
				assert.False(t, isBuildProvider)
			},
		},
		{
			name: "after close",
			newConn: func(_ *testing.T) *TestDoubleConnection {
				return &TestDoubleConnection{}
			},
			setupPrecondition: func(t *testing.T, p *Plugin) {
				require.NoError(t, p.Close())
			},
			checkResult: func(t *testing.T, isBuildProvider bool) {
				assert.False(t, isBuildProvider)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			conn := tt.newConn(t)
			p := newPlugin(defaultConfig, "", nil, slog.New(slog.DiscardHandler))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c

			if tt.setupPrecondition != nil {
				tt.setupPrecondition(t, p)
			}

			tt.checkResult(t, p.IsBuildProvider())
		})
	}
}
