package golang

import (
	"context"

	"github.com/skhome/gossip/api/plugin/protocol"
)

type Plugin struct {
	workspacePath string
}

// NewPluginHandler creates a new protocol.Handler for the Go plugin.
func NewPluginHandler() *protocol.Handler {
	plugin := &Plugin{}

	return &protocol.Handler{
		// lifecycle messages
		Initialize: plugin.Initialize,
		Shutdown:   plugin.Shutdown,
		Exit:       plugin.Exit,
	}
}

// Initialize handles the `initialize` message for the plugin.
func (p *Plugin) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	p.workspacePath = params.WorkspacePath

	return &protocol.InitializeResult{
		PluginInfo: &protocol.PluginInfo{
			Name: "go",
		},
	}, nil
}

// Shutdown handles the `shutdown` message for the plugin.
func (p *Plugin) Shutdown(ctx context.Context) error {
	return nil
}

// Exit handles the `exit` notification for the plugin.
func (p *Plugin) Exit(ctx context.Context) {
}
