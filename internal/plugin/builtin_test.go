package plugin_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/plugin/builtin/golang"
)

func TestRegistryRegister(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		existing    map[string]*protocol.Handler
		pluginName  string
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler)
	}{
		{
			name:       "register new plugin",
			pluginName: "alpha",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler) {
				require.Len(t, r, 1)
				got, err := r.Handler("alpha")
				require.NoError(t, err)
				assert.Same(t, h, got)
			},
		},
		{
			name:       "register alongside existing plugin",
			existing:   map[string]*protocol.Handler{"beta": {}},
			pluginName: "alpha",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler) {
				require.Len(t, r, 2)
				gotNew, err := r.Handler("alpha")
				require.NoError(t, err)
				assert.Same(t, h, gotNew)
				gotExisting, err := r.Handler("beta")
				require.NoError(t, err)
				assert.NotNil(t, gotExisting)
				assert.NotSame(t, h, gotExisting)
			},
		},
		{
			name:       "duplicate registration returns error and preserves original",
			existing:   map[string]*protocol.Handler{"alpha": {}},
			pluginName: "alpha",
			checkError: func(t *testing.T, err error) {
				var regErr plugin.PluginAlreadyRegisteredError
				require.ErrorAs(t, err, &regErr)
				assert.Equal(t, "alpha", string(regErr))
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, h *protocol.Handler) {
				require.Len(t, r, 1)
				got, err := r.Handler("alpha")
				require.NoError(t, err)
				assert.NotNil(t, got)
				assert.NotSame(t, h, got)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := make(plugin.BuiltInPluginRegistry)
			for name, orig := range tt.existing {
				require.NoError(t, r.Register(name, orig))
			}
			h := &protocol.Handler{}
			err := r.Register(tt.pluginName, h)
			if tt.checkError != nil {
				tt.checkError(t, err)
			}
			tt.checkResult(t, r, h)
		})
	}
}

func TestRegistryUnregister(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		existing    map[string]*protocol.Handler
		pluginName  string
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, r plugin.BuiltInPluginRegistry)
	}{
		{
			name:       "unregister unknown plugin returns error",
			pluginName: "alpha",
			checkError: func(t *testing.T, err error) {
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
				assert.Equal(t, "alpha", string(unknownErr))
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.Empty(t, r)
			},
		},
		{
			name:       "unregister registered plugin removes it and leaves others intact",
			existing:   map[string]*protocol.Handler{"alpha": {}, "beta": {}},
			pluginName: "alpha",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.Len(t, r, 1)
				got, err := r.Handler("beta")
				require.NoError(t, err)
				assert.NotNil(t, got)
				_, err = r.Handler("alpha")
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
			},
		},
		{
			name:       "unregister then re-register the same name",
			existing:   map[string]*protocol.Handler{"alpha": {}},
			pluginName: "alpha",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry) {
				require.Empty(t, r)
				h := &protocol.Handler{}
				require.NoError(t, r.Register("alpha", h))
				require.Len(t, r, 1)
				got, err := r.Handler("alpha")
				require.NoError(t, err)
				assert.Same(t, h, got)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := make(plugin.BuiltInPluginRegistry)
			for name, orig := range tt.existing {
				require.NoError(t, r.Register(name, orig))
			}
			err := r.Unregister(tt.pluginName)
			tt.checkError(t, err)
			tt.checkResult(t, r)
		})
	}
}

func TestRegistryUnregisterTwice(t *testing.T) {
	t.Parallel()

	r := make(plugin.BuiltInPluginRegistry)
	require.NoError(t, r.Register("alpha", &protocol.Handler{}))

	require.NoError(t, r.Unregister("alpha"))
	require.Empty(t, r)

	err := r.Unregister("alpha")
	var unknownErr plugin.PluginUnknownError
	require.ErrorAs(t, err, &unknownErr)
	assert.Equal(t, "alpha", string(unknownErr))
	require.Empty(t, r)
}

func TestRegistryHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		register    map[string]*protocol.Handler
		lookupName  string
		expectError bool
		checkResult func(t *testing.T, r plugin.BuiltInPluginRegistry, stored *protocol.Handler)
	}{
		{
			name:       "returns the stored handler (identity preserved)",
			register:   map[string]*protocol.Handler{"alpha": {}},
			lookupName: "alpha",
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, stored *protocol.Handler) {
				got, err := r.Handler("alpha")
				require.NoError(t, err)
				assert.Same(t, stored, got)
			},
		},
		{
			name:        "unknown name returns PluginUnknownError",
			register:    map[string]*protocol.Handler{"beta": {}},
			lookupName:  "alpha",
			expectError: true,
		},
		{
			name:       "entries are independent across names",
			register:   map[string]*protocol.Handler{"alpha": {}, "beta": {}},
			lookupName: "alpha",
			checkResult: func(t *testing.T, r plugin.BuiltInPluginRegistry, _ *protocol.Handler) {
				require.NoError(t, r.Unregister("alpha"))
				getAlpha, err := r.Handler("alpha")
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
				require.Nil(t, getAlpha)
				getBeta, err := r.Handler("beta")
				require.NoError(t, err)
				assert.NotNil(t, getBeta)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := make(plugin.BuiltInPluginRegistry)
			var stored *protocol.Handler
			for name, orig := range tt.register {
				require.NoError(t, r.Register(name, orig))
				if name == tt.lookupName {
					stored = orig
				}
			}
			_, err := r.Handler(tt.lookupName)
			if tt.expectError {
				var unknownErr plugin.PluginUnknownError
				require.ErrorAs(t, err, &unknownErr)
				assert.Equal(t, tt.lookupName, string(unknownErr))
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, r, stored)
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
