package plugin

import (
	"context"
	"errors"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/plugin/client"
)

type Plugin struct {
	client  *client.Client
	onClose func() error
}

func (p *Plugin) Close() error {
	return errors.Join(p.onClose(), p.client.Close())
}

func (p *Plugin) Initialize(ctx context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	var result protocol.InitializeResult
	if err := p.client.Call(ctx, protocol.MethodInitialize, params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
