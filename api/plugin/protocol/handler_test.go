package protocol_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
)

func jsonMessage(s string) *json.RawMessage {
	raw := json.RawMessage(s)
	return &raw
}

func TestCreatePluginCapabilities(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		setup       func(t *testing.T, h *protocol.Handler)
		checkResult func(t *testing.T, h *protocol.Handler, capabilities protocol.PluginCapabilities)
	}{
		{
			name: "version not provided",
			checkResult: func(t *testing.T, _ *protocol.Handler, capabilities protocol.PluginCapabilities) {
				assert.Nil(t, capabilities.VersionProvider)
			},
		},
		{
			name: "version provided",
			setup: func(_ *testing.T, h *protocol.Handler) {
				h.Version = func(_ context.Context, _ *protocol.VersionParams) (*protocol.VersionResult, error) {
					return &protocol.VersionResult{}, nil
				}
			},
			checkResult: func(t *testing.T, _ *protocol.Handler, capabilities protocol.PluginCapabilities) {
				require.NotNil(t, capabilities.VersionProvider)
				assert.False(t, capabilities.VersionProvider.ProvidesVersionControlData)
			},
		},
		{
			name: "build not provided",
			checkResult: func(t *testing.T, _ *protocol.Handler, capabilities protocol.PluginCapabilities) {
				assert.False(t, capabilities.BuildProvider)
			},
		},
		{
			name: "build provider capability set when build handler is present",
			setup: func(_ *testing.T, h *protocol.Handler) {
				h.Build = func(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
					return &protocol.BuildResult{}, nil
				}
			},
			checkResult: func(t *testing.T, _ *protocol.Handler, capabilities protocol.PluginCapabilities) {
				assert.True(t, capabilities.BuildProvider)
				assert.Nil(t, capabilities.VersionProvider)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare pre-conditions
			h := &protocol.Handler{}
			if tt.setup != nil {
				tt.setup(t, h)
			}

			// create capabilities
			capabilities := h.CreatePluginCapabilities()

			// check post-conditions
			if tt.checkResult != nil {
				tt.checkResult(t, h, capabilities)
			}
		})
	}
}

func TestHandleVersion(t *testing.T) {
	t.Parallel()

	want := &protocol.VersionResult{CurrentVersion: "1.2.3"}
	tests := []struct {
		name        string
		params      string
		setup       func(t *testing.T, h *protocol.Handler)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, result any, validMethod, validParams bool)
	}{
		{
			name: "before initialize",
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrNotInitialized)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name: "after shutdown",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
				_, _, _, err = h.Handle(t.Context(), protocol.MethodShutdown, jsonMessage("{}"))
				require.NoError(t, err)
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrShutdownInProgress)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name: "success",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
				h.Version = func(_ context.Context, _ *protocol.VersionParams) (*protocol.VersionResult, error) {
					return want, nil
				}
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Same(t, want, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name: "no version handler",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrVersionMethodNotSupported)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name:   "invalid params",
			params: "not json",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
				h.Version = func(_ context.Context, _ *protocol.VersionParams) (*protocol.VersionResult, error) {
					return &protocol.VersionResult{}, nil
				}
			},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.NotErrorIs(t, err, protocol.ErrNotInitialized)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.False(t, validParams)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare pre-conditions
			h := &protocol.Handler{}
			if tt.setup != nil {
				tt.setup(t, h)
			}
			params := tt.params
			if params == "" {
				params = "{}"
			}

			// send version request
			result, validMethod, validParams, err := h.Handle(t.Context(), protocol.MethodVersion, jsonMessage(params))

			// check post-conditions
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, result, validMethod, validParams)
			}
		})
	}
}

func TestHandleBuild(t *testing.T) {
	t.Parallel()

	want := &protocol.BuildResult{}
	tests := []struct {
		name        string
		params      string
		setup       func(t *testing.T, h *protocol.Handler)
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, result any, validMethod, validParams bool)
	}{
		{
			name: "before initialize",
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrNotInitialized)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name: "after shutdown",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
				_, _, _, err = h.Handle(t.Context(), protocol.MethodShutdown, jsonMessage("{}"))
				require.NoError(t, err)
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrShutdownInProgress)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name:   "success",
			params: `{"distDir":"/tmp/goship-dist"}`,
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
				h.Build = func(_ context.Context, params *protocol.BuildParams) (*protocol.BuildResult, error) {
					assert.Equal(t, "/tmp/goship-dist", params.DistDir)

					return want, nil
				}
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Same(t, want, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name: "no build handler",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
			},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrBuildMethodNotSupported)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.True(t, validParams)
			},
		},
		{
			name:   "invalid params",
			params: "not json",
			setup: func(t *testing.T, h *protocol.Handler) {
				_, _, _, err := h.Handle(t.Context(), protocol.MethodInitialize, jsonMessage("{}"))
				require.NoError(t, err)
				h.Build = func(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
					return &protocol.BuildResult{}, nil
				}
			},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.NotErrorIs(t, err, protocol.ErrNotInitialized)
			},
			checkResult: func(t *testing.T, result any, validMethod, validParams bool) {
				assert.Nil(t, result)
				assert.True(t, validMethod)
				assert.False(t, validParams)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare pre-conditions
			h := &protocol.Handler{}
			if tt.setup != nil {
				tt.setup(t, h)
			}
			params := tt.params
			if params == "" {
				params = "{}"
			}

			// send build request
			result, validMethod, validParams, err := h.Handle(t.Context(), protocol.MethodBuild, jsonMessage(params))

			// check post-conditions
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, result, validMethod, validParams)
			}
		})
	}
}

func TestNotify(t *testing.T) {
	t.Parallel()

	type call struct {
		method string
		params any
	}

	tests := []struct {
		name        string
		setup       func(t *testing.T, h *protocol.Handler, calls *[]call)
		method      string
		params      any
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, calls []call)
	}{
		{
			name:   "notify without a notifier returns ErrNotifierNotSet",
			method: protocol.MethodLog,
			params: protocol.LogParams{Message: "hello"},
			checkError: func(t *testing.T, err error) {
				require.ErrorIs(t, err, protocol.ErrNotifierNotSet)
			},
			checkResult: func(t *testing.T, calls []call) {
				assert.Empty(t, calls)
			},
		},
		{
			name: "notify forwards method and params to the notifier",
			setup: func(_ *testing.T, h *protocol.Handler, calls *[]call) {
				h.SetNotifier(func(_ context.Context, method string, params any) error {
					*calls = append(*calls, call{method: method, params: params})
					return nil
				})
			},
			method:     "custom/method",
			params:     map[string]any{"key": "value"},
			checkError: func(t *testing.T, err error) { require.NoError(t, err) },
			checkResult: func(t *testing.T, calls []call) {
				require.Len(t, calls, 1)
				assert.Equal(t, "custom/method", calls[0].method)
				assert.Equal(t, map[string]any{"key": "value"}, calls[0].params)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			h := &protocol.Handler{}
			var calls []call
			if tt.setup != nil {
				tt.setup(t, h, &calls)
			}

			err := h.Notify(t.Context(), tt.method, tt.params)

			tt.checkError(t, err)
			tt.checkResult(t, calls)
		})
	}
}
