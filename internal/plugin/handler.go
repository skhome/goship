package plugin

import (
	"context"
	"encoding/json"
	"log/slog"
	"maps"
	"slices"

	"github.com/skhome/goship/api/plugin/protocol"
)

// Handle implements the [client.Handler] interface for host-side requests.
func (p *Plugin) Handle(ctx context.Context, method string, jsonParams *json.RawMessage) (result any, validMethod, validParams bool, err error) {
	if method == protocol.MethodLog {
		validMethod = true
		var params protocol.LogParams
		if err = json.Unmarshal(*jsonParams, &params); err == nil {
			validParams = true
			p.Log(ctx, params)
		}
	}
	return result, validMethod, validParams, err
}

// Log implements the [protocol.MethodLog] method for logging messages from the plugin.
func (p *Plugin) Log(ctx context.Context, params protocol.LogParams) {
	lvl := toSlogLevels(params.Level)
	keys := slices.Sorted(maps.Keys(params.Attrs))
	attrs := make([]any, 0, len(keys))
	for _, key := range keys {
		attrs = append(attrs, slog.Any(key, params.Attrs[key]))
	}
	p.log.Log(ctx, lvl, params.Message, attrs...) // nolint:sloglint // message is from plugin, so we don't control it
}

func toSlogLevels(level protocol.LogLevel) slog.Level {
	switch level {
	case protocol.LogLevelDebug:
		return slog.LevelDebug
	case protocol.LogLevelInfo:
		return slog.LevelInfo
	case protocol.LogLevelWarn:
		return slog.LevelWarn
	case protocol.LogLevelError:
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
