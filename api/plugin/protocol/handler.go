package protocol

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
)

// ErrNotifierNotSet is returned when a plugin tries to send a message to the
// host but the handler was never connected to an outbound connection.
var ErrNotifierNotSet = errors.New("plugin notifier not set")

// NotifierFunc sends a single JSON-RPC message to the host. The server wires
// it to the outbound connection when the handler is served.
type NotifierFunc func(ctx context.Context, method string, params any) error

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                   Lifecycle Messages                    ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

type (
	// InitializeFn handles `initialize` messages.
	InitializeFn func(ctx context.Context, params *InitializeParams) (*InitializeResult, error)

	// ShutdownFn handles `shutdown` messages.
	ShutdownFn func(ctx context.Context) error

	// ExitFn handles `exit` notifications.
	ExitFn func(ctx context.Context)

	// VersionFn handles `prepare/version` messages.
	VersionFn func(ctx context.Context, params *VersionParams) (*VersionResult, error)

	// BuildFn handles `build/build` messages.
	BuildFn func(ctx context.Context, params *BuildParams) (*BuildResult, error)
)

// Handler encapsulates all message and notification handling implementations.
type Handler struct {
	// --- Lifecycle ---
	Initialize InitializeFn
	Shutdown   ShutdownFn
	Exit       ExitFn

	// --- Prepare ---
	Version VersionFn

	// --- Build ---
	Build BuildFn

	initialized bool
	shutdown    bool
	notifier    NotifierFunc
	lock        sync.Mutex
}

func (h *Handler) Handle(ctx context.Context, method string, jsonParams *json.RawMessage) (result any, validMethod, validParams bool, err error) {
	if h.IsShutdown() && method != MethodExit {
		return nil, true, true, ErrShutdownInProgress
	}
	if !h.IsInitialized() && method != MethodInitialize && method != MethodExit {
		return nil, true, true, ErrNotInitialized
	}

	switch method {
	// --- Lifecycle ---

	case MethodInitialize:
		validMethod = true
		var params InitializeParams
		if err = json.Unmarshal(*jsonParams, &params); err == nil {
			validParams = true
			if h.Initialize == nil {
				h.SetInitialized(true)
			} else {
				if result, err = h.Initialize(ctx, &params); err == nil {
					h.SetInitialized(true)
				}
			}
		}
	case MethodShutdown:
		validMethod = true
		validParams = true
		h.SetInitialized(false)
		h.SetShutdown(true)
		if h.Shutdown != nil {
			err = h.Shutdown(ctx)
		}
	case MethodExit:
		validMethod = true
		validParams = true
		if h.Exit != nil {
			h.Exit(ctx)
		}

	// --- Prepare ---

	case MethodVersion:
		validMethod = true
		var params VersionParams
		if err = json.Unmarshal(*jsonParams, &params); err == nil {
			validParams = true
			if h.Version == nil {
				err = ErrVersionMethodNotSupported
			} else {
				result, err = h.Version(ctx, &params)
			}
		}

	// --- Build ---

	case MethodBuild:
		validMethod = true
		var params BuildParams
		if err = json.Unmarshal(*jsonParams, &params); err == nil {
			validParams = true
			if h.Build == nil {
				err = ErrBuildMethodNotSupported
			} else {
				result, err = h.Build(ctx, &params)
			}
		}
	}

	return result, validMethod, validParams, err
}

func (h *Handler) IsInitialized() bool {
	h.lock.Lock()
	initialized := h.initialized
	defer h.lock.Unlock()
	return initialized
}

func (h *Handler) IsShutdown() bool {
	h.lock.Lock()
	shutdown := h.shutdown
	defer h.lock.Unlock()
	return shutdown
}

func (h *Handler) SetInitialized(initialized bool) {
	h.lock.Lock()
	h.initialized = initialized
	h.lock.Unlock()
}

func (h *Handler) SetShutdown(shutdown bool) {
	h.lock.Lock()
	h.shutdown = shutdown
	h.lock.Unlock()
}

func (h *Handler) CreatePluginCapabilities() PluginCapabilities {
	var capabilities PluginCapabilities
	if h.Version != nil {
		capabilities.VersionProvider = &VersionProvider{}
	}
	if h.Build != nil {
		capabilities.BuildProvider = true
	}
	return capabilities
}

// SetNotifier sets the outbound notifier used by [Handler.Notify] and
// [Handler.Log] to send messages to the host. The server calls it when the
// handler is served; handlers that are served without a connection keep the
// notifier unset and [Handler.Notify] returns [ErrNotifierNotSet].
func (h *Handler) SetNotifier(notifier NotifierFunc) {
	h.lock.Lock()
	h.notifier = notifier
	h.lock.Unlock()
}

// Notify sends a single JSON-RPC notification to the host. It returns
// [ErrNotifierNotSet] when the handler is not connected to a host.
func (h *Handler) Notify(ctx context.Context, method string, params any) error {
	h.lock.Lock()
	notifier := h.notifier
	h.lock.Unlock()

	if notifier == nil {
		return ErrNotifierNotSet
	}
	return notifier(ctx, method, params)
}

// Log sends a [MethodLog] notification to the host, forwarding a log message
// from the plugin to the host's logging.
func (h *Handler) Log(ctx context.Context, level slog.Level, message string, attrs ...slog.Attr) {
	params := LogParams{
		Level:   fromSlogLevel(level),
		Message: message,
		Attrs:   make(map[string]any, len(attrs)),
	}
	for _, attr := range attrs {
		params.Attrs[attr.Key] = attr.Value.Any()
	}
	_ = h.Notify(ctx, MethodLog, params)
}

func (h *Handler) Error(ctx context.Context, message string, attrs ...slog.Attr) {
	h.Log(ctx, slog.LevelError, message, attrs...)
}

func (h *Handler) Warn(ctx context.Context, message string, attrs ...slog.Attr) {
	h.Log(ctx, slog.LevelWarn, message, attrs...)
}

func (h *Handler) Info(ctx context.Context, message string, attrs ...slog.Attr) {
	h.Log(ctx, slog.LevelInfo, message, attrs...)
}

func (h *Handler) Debug(ctx context.Context, message string, attrs ...slog.Attr) {
	h.Log(ctx, slog.LevelDebug, message, attrs...)
}

func fromSlogLevel(level slog.Level) LogLevel {
	switch level {
	case slog.LevelDebug:
		return LogLevelDebug
	case slog.LevelInfo:
		return LogLevelInfo
	case slog.LevelWarn:
		return LogLevelWarn
	case slog.LevelError:
		return LogLevelError
	default:
		return LogLevelInfo
	}
}
