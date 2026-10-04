package plugin

import (
	"context"

	"github.com/skhome/gossip/api/plugin/protocol"
	proto "github.com/skhome/gossip/api/plugin/protocol"
	"github.com/skhome/gossip/internal/plugin/client"
)

type Plugin struct {
	client *client.Client
}

func (p *Plugin) Close() error {
	return p.client.Close()
}

func (p *Plugin) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	var result proto.InitializeResult
	if err := p.client.Call(ctx, proto.MethodInitialize, params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
