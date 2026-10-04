package client

import (
	"context"
	"log/slog"

	"github.com/sourcegraph/jsonrpc2"
)

// ClientOption defines a function type for configuring a Client.
type ClientOption func(client *Client)

// WithLogger sets a custom logger for the Client.
func WithLogger(logger *slog.Logger) ClientOption {
	return func(client *Client) {
		client.log = logger
	}
}

// Client is a JSON-RPC plugin client that communicates with a plugin (server) over a stream.
type Client struct {
	log     *slog.Logger
	conn    *jsonrpc2.Conn
	handler Handler
}

// NewClient creates a new Client with the given Handler and optional configuration options.
func NewClient(handler Handler, opts ...ClientOption) *Client {
	client := &Client{handler: handler, log: slog.Default()}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

func (c *Client) Call(ctx context.Context, initialize string, params any, result any) error {
	return c.conn.Call(ctx, initialize, params, result)
}
