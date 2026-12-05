package server_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/api/plugin/server"
)

func TestNotifierInjectedOnConnect(t *testing.T) {
	t.Parallel()

	type captured struct {
		method string
		params any
	}

	tests := []struct {
		name       string
		logInInit  bool
		expectLogs bool
		checkLogs  func(t *testing.T, logs []captured)
	}{
		{
			name:       "plugin can notify the host after connect",
			logInInit:  true,
			expectLogs: true,
			checkLogs: func(t *testing.T, logs []captured) {
				require.Len(t, logs, 1)
				assert.Equal(t, protocol.MethodLog, logs[0].method)
				raw, ok := logs[0].params.(*json.RawMessage)
				require.True(t, ok)
				var params protocol.LogParams
				require.NoError(t, json.Unmarshal(*raw, &params))
				assert.Equal(t, protocol.LogLevelInfo, params.Level)
				assert.Equal(t, "hello from plugin", params.Message)
			},
		},
		{
			name:       "handler without an initialize log receives nothing",
			logInInit:  false,
			expectLogs: false,
			checkLogs: func(t *testing.T, logs []captured) {
				assert.Empty(t, logs)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()

			var (
				mu   sync.Mutex
				logs []captured
			)

			var h *protocol.Handler
			h = &protocol.Handler{
				Initialize: func(_ context.Context, _ *protocol.InitializeParams) (*protocol.InitializeResult, error) {
					if tt.logInInit {
						h.Log(ctx, slog.LevelInfo, "hello from plugin")
					}
					return &protocol.InitializeResult{PluginInfo: &protocol.PluginInfo{Name: "test"}}, nil
				},
			}

			hostCC, pluginSC := net.Pipe()

			s := server.NewServer(h)
			s.Connect(ctx, pluginSC)

			clientConn := jsonrpc2.NewConn(ctx, jsonrpc2.NewBufferedStream(hostCC, jsonrpc2.VSCodeObjectCodec{}), jsonrpc2.HandlerWithError(
				func(_ context.Context, _ *jsonrpc2.Conn, request *jsonrpc2.Request) (any, error) {
					mu.Lock()
					defer mu.Unlock()
					logs = append(logs, captured{method: request.Method, params: request.Params})
					return nil, nil
				},
			))

			var result protocol.InitializeResult
			err := clientConn.Call(ctx, protocol.MethodInitialize, &protocol.InitializeParams{}, &result)
			require.NoError(t, err)
			require.NotNil(t, result.PluginInfo)
			assert.Equal(t, "test", result.PluginInfo.Name)

			// notifications are dispatched asynchronously, give them a moment
			if tt.expectLogs {
				assert.Eventually(t, func() bool {
					mu.Lock()
					defer mu.Unlock()
					return len(logs) > 0
				}, time.Second, 10*time.Millisecond)
			} else {
				time.Sleep(50 * time.Millisecond)
			}

			mu.Lock()
			tt.checkLogs(t, logs)
			mu.Unlock()

			require.NoError(t, clientConn.Close())
			require.NoError(t, s.Close())
		})
	}
}
