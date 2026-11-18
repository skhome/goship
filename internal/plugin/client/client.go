package client

import (
	"context"
	"errors"
	"log/slog"

	"github.com/sourcegraph/jsonrpc2"
)

var ErrNotConnected = errors.New("client is not connected to a plugin")

// DefaultClientOption defines a function type for configuring a Client.
type DefaultClientOption func(client *Client)

// WithLogger sets a custom logger for the Client.
func WithLogger(logger *slog.Logger) DefaultClientOption {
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
func NewClient(handler Handler, opts ...DefaultClientOption) *Client {
	client := &Client{handler: handler, log: slog.Default()}
	for _, opt := range opts {
		opt(client)
	}
	return client
}

// Call initiates a JSON-RPC call using the specified method and params, and
// waits for the response. If the response is successful, its result is stored
// in result (a pointer to a value that can be JSON-unmarshaled into);
// otherwise, a non-nil error is returned.
func (c *Client) Call(ctx context.Context, method string, params, result any) error {
	if c.conn == nil {
		return ErrNotConnected
	}
	return c.conn.Call(ctx, method, params, result)
}

// Notify sends a JSON-RPC notification using the specified method and params.
// It returns once the notification has been sent and does not wait for a response.
func (c *Client) Notify(ctx context.Context, method string, params any) error {
	if c.conn == nil {
		return ErrNotConnected
	}
	return c.conn.Notify(ctx, method, params)
}
