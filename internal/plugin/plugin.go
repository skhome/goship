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

// Plugin is a client for communicating with a plugin over the plugin protocol.
type Plugin struct {
	client       *client.Client
	log          *slog.Logger
	onClose      func() error
	info         *protocol.PluginInfo
	capabilities protocol.PluginCapabilities
}

type PluginCloseFunc func() error

// WithLogger sets a custom logger for the Plugin.
func (p *Plugin) WithLogger(logger *slog.Logger) *Plugin {
	p.log = logger
	return p
}

// New creates a new Plugin.
func New(pluginClient *client.Client, onClose PluginCloseFunc) *Plugin {
	return &Plugin{
		client:  pluginClient,
		onClose: onClose,
		log:     slog.Default(),
	}
}

func (p *Plugin) Close() error {
	var onErr, clientErr error
	if p.onClose != nil {
		onErr = p.onClose()
	}
	clientErr = p.client.Close()
	return errors.Join(onErr, clientErr)
}

// Shutdown asks the plugin to shut down by calling its `shutdown` method.
func (p *Plugin) Shutdown(ctx context.Context) {
	if p.client == nil {
		return
	}

	err := p.client.Call(ctx, protocol.MethodShutdown, struct{}{}, nil)
	if err == nil {
		return
	}

	var rpcErr *jsonrpc2.Error
	if errors.As(err, &rpcErr) && rpcErr.Code == int64(protocol.ErrorCodeNotInitialized) {
		// plugin never completed initialization, so there is nothing to clean up
		return
	}

	// the connection may be gone, but a shutdown failure is not fatal
	p.log.WarnContext(ctx, "plugin shutdown failed", slog.String("error", err.Error()))
}

// Initialize sends the `initialize` request to the plugin.
func (p *Plugin) Initialize(ctx context.Context, workspacePath string, config any) error {
	processID := os.Getpid()
	params := &protocol.InitializeParams{
		ProcessID:     &processID,
		HostInfo:      &protocol.HostInfo{Name: "goship"}, // TODO: pass version
		WorkspacePath: workspacePath,
		Config:        config,
	}

	var result protocol.InitializeResult
	if err := p.client.Call(ctx, protocol.MethodInitialize, params, &result); err != nil {
		return err
	}

	p.info = result.PluginInfo
	p.capabilities = result.Capabilities

	return nil
}
