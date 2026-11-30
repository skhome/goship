package protocol

import (
	"context"
	"encoding/json"
	"sync"
)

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
