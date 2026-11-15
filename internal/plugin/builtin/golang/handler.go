package golang

import (
	"context"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin"
)

type Plugin struct {
	workspacePath string
}

func init() {
	if err := plugin.Register("go", NewPluginHandler()); err != nil {
		panic(err)
	}
}

// NewPluginHandler creates a new protocol.Handler for the Go plugin.
func NewPluginHandler() *protocol.Handler {
	p := &Plugin{}

	return &protocol.Handler{
		// lifecycle messages
		Initialize: p.Initialize,
		Shutdown:   p.Shutdown,
		Exit:       p.Exit,
	}
}

// Initialize handles the `initialize` message for the plugin.
func (p *Plugin) Initialize(
	_ context.Context,
	params *protocol.InitializeParams,
) (*protocol.InitializeResult, error) {
	p.workspacePath = params.WorkspacePath

	return &protocol.InitializeResult{
		PluginInfo: &protocol.PluginInfo{
			Name: "go",
		},
	}, nil
}

// Shutdown handles the `shutdown` message for the plugin.
func (p *Plugin) Shutdown(_ context.Context) error {
	return nil
}

// Exit handles the `exit` notification for the plugin.
func (p *Plugin) Exit(_ context.Context) {
}
