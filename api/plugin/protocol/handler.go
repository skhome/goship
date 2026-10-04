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
	if !h.IsInitialized() && method != MethodInitialize {
		return nil, true, true, ErrNotInitialized
	}

	switch method {

	// --- Lifecycle ---

	case MethodInitialize:
		if h.Initialize != nil {
			validMethod = true
			var params InitializeParams
			if err = json.Unmarshal(*jsonParams, &params); err == nil {
				validParams = true
				if result, err = h.Initialize(ctx, &params); err == nil {
					h.SetInitialized(true)
				}
			}
		}
	case MethodShutdown:
		h.SetInitialized(false)
		if h.Shutdown != nil {
			validMethod = true
			validParams = true
			err = h.Shutdown(ctx)
		}
	case MethodExit:
		if h.Exit != nil {
			validMethod = true
			validParams = true
			h.Exit(ctx)
		}
	}

	return result, validMethod, validParams, err
}

func (h *Handler) IsInitialized() bool {
	h.lock.Lock()
	defer h.lock.Unlock()
	return h.initialized
}

func (h *Handler) SetInitialized(initialized bool) {
	h.lock.Lock()
	h.initialized = initialized
	h.lock.Unlock()
}

func (h *Handler) CreatePluginCapabilities() *PluginCapabilities {
	capabilities := new(PluginCapabilities)
	return capabilities
}
