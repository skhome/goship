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

var (
	ErrPluginAlreadyClosed  = errors.New("plugin already closed")
	ErrPluginNotInitialized = errors.New("plugin not initialized")
	ErrPluginShutdown       = errors.New("plugin already shut down")
)

type Interface interface {
	// Initialize sends the `initialize` request to the plugin.
	Initialize(ctx context.Context, settings Settings) error
	// Name returns the name of the plugin
	// Must only be called after plugin has been initialized.
	Name() string
	// IsVersionProvider returns wether this plugin provides version control system metadata about the current workspace.
	// Must only be called after plugin has been initialized.
	IsVersionProvider() bool
	// Version sends the `prepare/version` request to the plugin to collect version information about the workspace.
	// Must only be called after the plugin has been initialized and reports the VersionProvider capability
	// (see [Interface.IsVersionProvider]).
	Version(ctx context.Context) (*protocol.VersionResult, error)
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

// Initialize implements [Interface.Initialize].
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

// Name implements [Interface.Name].
func (p *Plugin) Name() string {
	if !p.isInitialized || p.isShutdown || p.isClosed || p.info == nil {
		return "unknown"
	}
	return p.info.Name
}

// IsVersionProvider implements [Interface.IsVersionProvider].
func (p *Plugin) IsVersionProvider() bool {
	if !p.isInitialized || p.isShutdown || p.isClosed {
		return false
	}
	return p.capabilities.VersionProvider != nil
}

// Version implements [Interface.Version].
func (p *Plugin) Version(ctx context.Context) (*protocol.VersionResult, error) {
	if p.isShutdown {
		return nil, ErrPluginShutdown
	}
	if p.isClosed {
		return nil, ErrPluginAlreadyClosed
	}
	if !p.isInitialized {
		return nil, ErrPluginNotInitialized
	}

	params := new(protocol.VersionParams)
	var result protocol.VersionResult
	if err := p.client.Call(ctx, protocol.MethodVersion, params, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Shutdown implements [Interface.Shutdown].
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

// Exit implements [Interface.Exit].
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

// Close implements [Interface.Close].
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
