package plugin

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin/client"
)

var ErrPluginAlreadyClosed = errors.New("plugin already closed")

type Interface interface {
	// Initialize sends the `initialize` request to the plugin.
	Initialize(ctx context.Context, settings Settings) error
	// Shutdown asks the plugin to shut down by calling its `shutdown` method.
	Shutdown(ctx context.Context)
	// Exit asks the plugin to exit its process by sending the `exit` notification.
	Exit(ctx context.Context)
	// Close closes the plugin client and calls the onClose function if it is set.
	Close() error
}

// Settings carries the host settings a plugin needs during initialization.
// *cli.EnvSettings satisfies this interface.
type Settings interface {
	Workspace() string
	IsVerbose() bool
}

// Plugin is a client for communicating with a plugin over the plugin protocol.
type Plugin struct {
	client        *client.Client
	log           *slog.Logger
	onClose       func() error
	config        any
	info          *protocol.PluginInfo
	capabilities  protocol.PluginCapabilities
	isInitialized bool
	isShutdown    bool
	isClosed      bool
}

type PluginCloseFunc func() error

// New creates a new Plugin.
func New(pluginClient *client.Client, config any, onClose PluginCloseFunc, logger *slog.Logger) *Plugin {
	return &Plugin{
		client:        pluginClient,
		config:        config,
		onClose:       onClose,
		log:           logger,
		isInitialized: false,
		isShutdown:    false,
		isClosed:      false,
	}
}

// IsInitialized reports whether the plugin has been initialized successfully.
func (p *Plugin) IsInitialized() bool {
	return p.isInitialized
}

// IsShutdown reports whether the plugin has been shut down.
func (p *Plugin) IsShutdown() bool {
	return p.isShutdown
}

// Initialize sends the `initialize` request to the plugin.
func (p *Plugin) Initialize(ctx context.Context, settings Settings) error {
	if p.isInitialized || p.isShutdown || p.isClosed {
		return nil
	}

	processID := os.Getpid()
	params := &protocol.InitializeParams{
		ProcessID:     &processID,
		HostInfo:      &protocol.HostInfo{Name: "goship"}, // TODO: pass version
		WorkspacePath: settings.Workspace(),
		Verbose:       settings.IsVerbose(),
		Config:        p.config,
	}

	var result protocol.InitializeResult
	if err := p.client.Call(ctx, protocol.MethodInitialize, params, &result); err != nil {
		return err
	}

	p.info = result.PluginInfo
	p.capabilities = result.Capabilities
	p.isInitialized = true

	return nil
}

// Shutdown asks the plugin to shut down by calling its `shutdown` method.
func (p *Plugin) Shutdown(ctx context.Context) {
	if !p.isInitialized || p.isShutdown || p.isClosed {
		return
	}

	err := p.client.Call(ctx, protocol.MethodShutdown, nil, nil)
	if err != nil {
		// shutdown is the last request a plugin receives, so an error here is not fatal
		p.log.WarnContext(ctx, "plugin shutdown failed", slog.String("error", err.Error()))
	}

	p.isShutdown = true
}

// Exit asks the plugin to exit its process by sending the `exit` notification.
func (p *Plugin) Exit(ctx context.Context) {
	if p.isClosed {
		return
	}

	err := p.client.Notify(ctx, protocol.MethodExit, nil)
	if err != nil {
		// exit is the last message a plugin receives, so an error here is not fatal
		p.log.WarnContext(ctx, "plugin exit failed", slog.String("error", err.Error()))
	}
}

// Close closes the plugin client and calls the onClose function if it is set.
func (p *Plugin) Close() error {
	if p.isClosed {
		return ErrPluginAlreadyClosed
	}
	var onErr, clientErr error
	clientErr = p.client.Close()
	if p.onClose != nil {
		onErr = p.onClose()
	}

	// A plugin that closed the connection itself (e.g. on receiving `exit`)
	// already shut it down, so re-closing it reports it as closed.
	if errors.Is(clientErr, jsonrpc2.ErrClosed) {
		clientErr = nil
	}
	if errors.Is(onErr, jsonrpc2.ErrClosed) {
		onErr = nil
	}

	if clientErr == nil && onErr == nil {
		p.isClosed = true
		return nil
	}

	return errors.Join(clientErr, onErr)
}
