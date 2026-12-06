package client

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/sourcegraph/jsonrpc2"
)

var ErrNotConnected = errors.New("client is not connected to a plugin")

// ClientOption defines a function type for configuring a Client.
type ClientOption func(client *Client)

// WithLogger sets a custom logger for the Client.
func WithLogger(logger *slog.Logger) ClientOption {
	return func(client *Client) {
		client.log = logger
	}
}

// WithConnection sets a custom JSON-RPC connection for the Client.
func WithConnection(conn jsonrpc2.JSONRPC2) ClientOption {
	return func(client *Client) {
		client.conn = conn
	}
}

// Client is a JSON-RPC plugin client that communicates with a plugin (server) over a stream.
type Client struct {
	log     *slog.Logger
	conn    jsonrpc2.JSONRPC2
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

// Call initiates a JSON-RPC call using the specified method and params, and
// waits for the response. If the response is successful, its result is stored
// in result (a pointer to a value that can be JSON-unmarshaled into);
// otherwise, a non-nil error is returned.
func (c *Client) Call(ctx context.Context, method string, params, result any) error {
	if c.conn == nil {
		return ErrNotConnected
	}
	return toUserError(c.conn.Call(ctx, method, params, result))
}

// toUserError translates a JSON-RPC error response into a user-facing error.
// The protocol-level error code is an implementation detail, so it is dropped:
// the message becomes the error string, and the response data - if it decodes
// to a string - is appended after a colon.
func toUserError(err error) error {
	var rpcErr *jsonrpc2.Error
	if !errors.As(err, &rpcErr) {
		return err
	}
	message := rpcErr.Message
	if rpcErr.Data != nil {
		var data string
		if jsonErr := json.Unmarshal(*rpcErr.Data, &data); jsonErr == nil && data != "" {
			message = rpcErr.Message + ": " + data
		}
	}
	return remoteError(message)
}

// remoteError carries the user-facing message of a JSON-RPC error response.
type remoteError string

func (e remoteError) Error() string {
	return string(e)
}

// Notify sends a JSON-RPC notification using the specified method and params.
// It returns once the notification has been sent and does not wait for a response.
func (c *Client) Notify(ctx context.Context, method string, params any) error {
	if c.conn == nil {
		return ErrNotConnected
	}
	return c.conn.Notify(ctx, method, params)
}
