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
	// ErrPluginAlreadyClosed is returned when a method is called on a plugin that has already been closed.
	ErrPluginAlreadyClosed = errors.New("plugin already closed")
	// ErrPluginNotInitialized is returned when a method is called before the plugin has been initialized.
	ErrPluginNotInitialized = errors.New("plugin not initialized")
	// ErrPluginShutdown is returned when a method is called after the plugin has been shut down.
	ErrPluginShutdown = errors.New("plugin already shut down")
)

// Lifecycle interface contains all plugin methods that govern the lifecycle of a plugin.
type Lifecycle interface {
	// Initialize sends the `initialize` request to the plugin.
	Initialize(ctx context.Context, workspace string, verbose bool) error
	// Shutdown asks the plugin to shut down by calling its `shutdown` method.
	Shutdown(ctx context.Context)
	// Exit asks the plugin to exit its process by sending the `exit` notification.
	Exit(ctx context.Context)
	// Close closes the plugin client and calls the onClose function if it is set.
	Close() error
}

// Identity interface contains the methods that identify a plugin.
type Identity interface {
	// Name returns the name of the plugin.
	// Is only available after the plugin has been initialized.
	Name() string
}

// Plugin is a client for communicating with a plugin over the plugin protocol.
type Plugin struct {
	client        *client.Client
	log           *slog.Logger
	onClose       func() error
	config        any
	project       string
	info          *protocol.PluginInfo
	capabilities  protocol.PluginCapabilities
	isInitialized bool
	isShutdown    bool
	isClosed      bool
}

// PluginCloseFunc is an on-close callback invoked when a plugin is closed,
// e.g. to terminate an external plugin process.
type PluginCloseFunc func() error

// newPlugin creates a new Plugin for communicating with a plugin client.
// logger must not be nil, config and onClose may be nil.
func newPlugin(config any, project string, onClose PluginCloseFunc, logger *slog.Logger) *Plugin {
	return &Plugin{
		config:        config,
		project:       project,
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

// Initialize implements [Lifecycle.Initialize].
func (p *Plugin) Initialize(ctx context.Context, workspace string, verbose bool) error {
	if p.isInitialized || p.isShutdown || p.isClosed {
		return nil
	}

	processID := os.Getpid()
	params := &protocol.InitializeParams{
		ProcessID:     &processID,
		HostInfo:      &protocol.HostInfo{Name: "goship"}, // TODO: pass version
		WorkspacePath: workspace,
		Project:       p.project,
		Verbose:       verbose,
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

// Name implements [Identity.Name].
// When the plugin is not initialized, already shut down, closed, or did not report a name, it returns "unknown".
func (p *Plugin) Name() string {
	if !p.isInitialized || p.isShutdown || p.isClosed || p.info == nil {
		return "unknown"
	}
	return p.info.Name
}

// IsVersionProvider reports whether the plugin provides version control system metadata about the current workspace.
// It reports false when the plugin is not initialized, already shut down, or closed.
func (p *Plugin) IsVersionProvider() bool {
	if !p.isInitialized || p.isShutdown || p.isClosed {
		return false
	}
	return p.capabilities.VersionProvider != nil
}

// IsBuildProvider reports whether the plugin provides the capability to compile source code in the
// workspace into binary artifacts. It reports false when the plugin is not initialized, already
// shut down, or closed.
func (p *Plugin) IsBuildProvider() bool {
	if !p.isInitialized || p.isShutdown || p.isClosed {
		return false
	}
	return p.capabilities.BuildProvider
}

// Version sends the `prepare/version` request to the plugin to collect version information about the workspace.
// It returns [ErrPluginShutdown], [ErrPluginAlreadyClosed], or [ErrPluginNotInitialized] depending on the plugin state.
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

// Build sends the `build/build` request to the plugin to compile the source code in the
// workspace into binary artifacts.
// It returns [ErrPluginShutdown], [ErrPluginAlreadyClosed], or [ErrPluginNotInitialized] depending on the plugin state.
func (p *Plugin) Build(ctx context.Context, params *protocol.BuildParams) (*protocol.BuildResult, error) {
	if p.isShutdown {
		return nil, ErrPluginShutdown
	}
	if p.isClosed {
		return nil, ErrPluginAlreadyClosed
	}
	if !p.isInitialized {
		return nil, ErrPluginNotInitialized
	}

	var result protocol.BuildResult
	if err := p.client.Call(ctx, protocol.MethodBuild, params, &result); err != nil {
		return nil, err
	}

	return &result, nil
}

// Shutdown implements [Lifecycle.Shutdown].
// It is a no-op when the plugin is not initialized, already shut down, or closed.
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

// Exit implements [Lifecycle.Exit].
// It is a no-op when the plugin is already closed.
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

// Close implements [Lifecycle.Close].
// A second invocation of Close returns [ErrPluginAlreadyClosed].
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
