package plugin

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin/client"
)

type testSlogHandler struct {
	records []slog.Record
}

var _ slog.Handler = (*testSlogHandler)(nil)

func (h *testSlogHandler) Enabled(context.Context, slog.Level) bool {
	return true
}

func (h *testSlogHandler) Handle(_ context.Context, record slog.Record) error {
	h.records = append(h.records, record)
	return nil
}

func (h *testSlogHandler) WithAttrs([]slog.Attr) slog.Handler {
	return h
}

func (h *testSlogHandler) WithGroup(string) slog.Handler {
	return h
}

func TestPluginLog(t *testing.T) {
	t.Parallel()

	hasLogRecord := func(records []slog.Record, level slog.Level, message string) assert.Comparison {
		return func() bool {
			return slices.ContainsFunc(records, func(r slog.Record) bool {
				return r.Level == level && strings.Contains(r.Message, message)
			})
		}
	}

	tests := []struct {
		name        string
		params      protocol.LogParams
		checkResult func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler)
	}{
		{
			name: "info message with attrs",
			params: protocol.LogParams{
				Level:   protocol.LogLevelInfo,
				Message: "hello world",
				Attrs:   map[string]any{"stage": "build", "count": 3},
			},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				idx := slices.IndexFunc(h.records, func(r slog.Record) bool {
					return r.Message == "hello world"
				})
				require.NotEqual(t, -1, idx, "expected an info record for \"hello world\"")
				record := h.records[idx]
				assert.Equal(t, slog.LevelInfo, record.Level)
				got := make(map[string]any, record.NumAttrs())
				record.Attrs(func(attr slog.Attr) bool {
					got[attr.Key] = attr.Value.Any()
					return true
				})
				assert.Equal(t, map[string]any{"stage": "build", "count": int64(3)}, got)
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:   "debug level",
			params: protocol.LogParams{Level: protocol.LogLevelDebug, Message: "debug message"},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				assert.Condition(t, hasLogRecord(h.records, slog.LevelDebug, "debug message"), "expected a debug message")
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:   "warn level",
			params: protocol.LogParams{Level: protocol.LogLevelWarn, Message: "warning message"},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				assert.Condition(t, hasLogRecord(h.records, slog.LevelWarn, "warning message"), "expected a warn message")
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:   "error level",
			params: protocol.LogParams{Level: protocol.LogLevelError, Message: "error message"},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				assert.Condition(t, hasLogRecord(h.records, slog.LevelError, "error message"), "expected an error message")
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:   "missing level defaults to info",
			params: protocol.LogParams{Message: "info message"},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				assert.Condition(t, hasLogRecord(h.records, slog.LevelInfo, "info message"), "expected an info message")
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:   "unknown level defaults to info",
			params: protocol.LogParams{Level: "trace", Message: "info message"},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				assert.Condition(t, hasLogRecord(h.records, slog.LevelInfo, "info message"), "expected an info message")
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name: "attrs are emitted in sorted key order",
			params: protocol.LogParams{
				Level:   protocol.LogLevelInfo,
				Message: "hello world",
				Attrs:   map[string]any{"goos": "linux", "goarch": "arm64", "name": "goship", "path": "."},
			},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				idx := slices.IndexFunc(h.records, func(r slog.Record) bool {
					return r.Message == "hello world"
				})
				require.NotEqual(t, -1, idx, "expected an info record for \"hello world\"")
				var keys []string
				h.records[idx].Attrs(func(attr slog.Attr) bool {
					keys = append(keys, attr.Key)
					return true
				})
				assert.Equal(t, []string{"goarch", "goos", "name", "path"}, keys)
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
		{
			name:   "no attrs",
			params: protocol.LogParams{Level: protocol.LogLevelInfo, Message: "bare message"},
			checkResult: func(t *testing.T, conn *TestDoubleConnection, h *testSlogHandler) {
				idx := slices.IndexFunc(h.records, func(r slog.Record) bool {
					return r.Message == "bare message" && r.Level == slog.LevelInfo
				})
				require.NotEqual(t, -1, idx, "expected an info record for \"bare message\"")
				require.Zero(t, h.records[idx].NumAttrs())
				assert.Empty(t, conn.LifecycleCalls)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			conn := &TestDoubleConnection{}
			h := &testSlogHandler{}
			p := newPlugin(nil, "", nil, slog.New(h))
			c := client.NewClient(p, client.WithConnection(conn))
			p.client = c
			p.Log(t.Context(), tt.params)
			tt.checkResult(t, conn, h)
		})
	}
}
