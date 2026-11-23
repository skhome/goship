package plugin_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/api/plugin/server"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/plugin/builtin/golang"
)

func TestBuiltinRegistryRegister(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pluginName  string
		setup       func(t *testing.T, r plugin.BuiltInPluginRegistry)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler)
	}{
		{
			name:       "register new",
			pluginName: "new",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler) {
				actual, err := r.Handler("new")
				require.NoError(t, err)
				assert.Same(t, h, actual)
			},
		},
		{
			name:       "register alongside existing",
			pluginName: "new",
			setup: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.NoError(t, r.Register("existing", &protocol.Handler{}))
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler) {
				actual, err := r.Handler("new")
				require.NoError(t, err)
				assert.Same(t, h, actual)

				existing, err := r.Handler("existing")
				require.NoError(t, err)
				assert.NotSame(t, h, existing)
			},
		},
		{
			name:       "duplicate registration",
			pluginName: "plug",
			setup: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.NoError(t, r.Register("plug", &protocol.Handler{}))
			},
			checkError: func(t *testing.T, err error) {
				var regErr plugin.PluginAlreadyRegisteredError
				require.ErrorAs(t, err, &regErr)
				assert.Equal(t, "plug", string(regErr))
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler) {
				actual, err := r.Handler("plug")
				require.NoError(t, err)
				assert.NotSame(t, h, actual)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare pre-conditions
			r := make(plugin.BuiltInPluginRegistry)
			if tt.setup != nil {
				tt.setup(t, r)
			}
			h := &protocol.Handler{}

			// run registration
			err := r.Register(tt.pluginName, h)

			// check post-conditions
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, r, h)
			}
		})
	}
}

func TestRegistryUnregister(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pluginName  string
		setup       func(t *testing.T, r plugin.BuiltInPluginRegistry)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, r plugin.BuiltInPluginRegistry)
	}{
		{
			name:       "unregister unknown",
			pluginName: "plug",
			checkError: func(t *testing.T, err error) {
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
				assert.Equal(t, "plug", string(unknownErr))
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.Empty(t, r)
			},
		},
		{
			name:       "unregister registered plugin",
			pluginName: "plug",
			setup: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.NoError(t, r.Register("plug", &protocol.Handler{}))
			},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				_, err := r.Handler("plug")
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
				assert.Equal(t, "plug", string(unknownErr))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare pre-conditions
			r := make(plugin.BuiltInPluginRegistry)
			if tt.setup != nil {
				tt.setup(t, r)
			}

			// run de-registration
			err := r.Unregister(tt.pluginName)

			// check post-conditions
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, r)
			}
		})
	}
}

func TestRegistryHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		pluginName  string
		setup       func(t *testing.T, r plugin.BuiltInPluginRegistry) *protocol.Handler
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, stored *protocol.Handler, actual server.Handler)
	}{
		{
			name:       "return stored handler",
			pluginName: "plug",
			setup: func(t *testing.T, r plugin.BuiltInPluginRegistry) *protocol.Handler {
				handler := &protocol.Handler{}
				require.NoError(t, r.Register("plug", handler))
				return handler
			},
			checkResult: func(t *testing.T, stored *protocol.Handler, actual server.Handler) {
				assert.Same(t, stored, actual)
			},
		},
		{
			name:       "unknown plugin",
			pluginName: "plug",
			checkError: func(t *testing.T, err error) {
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
				assert.Equal(t, "plug", string(unknownErr))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare pre-conditions
			r := make(plugin.BuiltInPluginRegistry)
			var stored *protocol.Handler
			if tt.setup != nil {
				stored = tt.setup(t, r)
			}

			// retrieve plugin handler
			actual, err := r.Handler(tt.pluginName)

			// check post-conditions
			// check post-conditions
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, stored, actual)
			}
		})
	}
}

func TestNewBuiltinPlugin(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	registry := make(plugin.BuiltInPluginRegistry)
	require.NoError(t, registry.Register(golang.Name, golang.NewPluginHandler()))
	h, err := registry.Handler(golang.Name)
	require.NoError(t, err)

	p := plugin.NewBuiltinPlugin(ctx, "config-payload", nil, h, testLogger())
	require.NotNil(t, p)
	require.False(t, p.IsInitialized())
	require.False(t, p.IsShutdown())

	require.NoError(t, p.Initialize(ctx, fakeSettings{workspace: "/tmp/w"}))
	require.True(t, p.IsInitialized())
	require.False(t, p.IsShutdown())

	p.Shutdown(ctx)
	require.True(t, p.IsShutdown())

	p.Exit(ctx)

	// give the server side time to process the exit notification and close
	// its connection, so that our Close does not race the handler
	time.Sleep(100 * time.Millisecond)

	require.NoError(t, p.Close())

	err = p.Close()
	assert.ErrorIs(t, err, plugin.ErrPluginAlreadyClosed)
}
