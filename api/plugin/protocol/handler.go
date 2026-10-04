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
	// InitializeFunc handles `initialize` messages.
	InitializeFunc func(ctx context.Context, params *InitializeParams) (*InitializeResult, error)

	// ShutdownFunc handles `shutdown` messages.
	ShutdownFunc func(ctx context.Context) error

	// ExitFunc handles `exit` notifications.
	ExitFunc func(ctx context.Context)
)

// Handler encapsulates all message and notification handling implementations.
type Handler struct {
	// --- Lifecycle ---
	Initialize InitializeFunc
	Shutdown   ShutdownFunc
	Exit       ExitFunc

	initialized bool
	shutdown    bool
	lock        sync.Mutex
}

func (h *Handler) Handle(ctx context.Context, method string, jsonParams *json.RawMessage) (result any, validMethod bool, validParams bool, err error) {
	if !h.IsInitialized() && method != MethodInitialize && method != MethodExit {
		return nil, true, true, ErrNotInitialized
	}
	if h.IsShutdown() && method != MethodExit {
		return nil, true, true, ErrShutdownInProgress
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

func (h *Handler) CreatePluginCapabilities() *PluginCapabilities {
	capabilities := new(PluginCapabilities)
	return capabilities
}
