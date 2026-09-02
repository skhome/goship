package plugin

import (
	"context"
	"errors"
	"io"
	"os/exec"

	proto "github.com/skhome/gossip/api/plugin/protocol"
	"github.com/sourcegraph/jsonrpc2"
)

var _ io.ReadWriteCloser = new(stdrwc)

type stdrwc struct {
	stdIn  io.WriteCloser
	stdOut io.ReadCloser
}

func (c *stdrwc) Read(p []byte) (n int, err error) {
	return c.stdOut.Read(p)
}

func (c *stdrwc) Write(p []byte) (n int, err error) {
	return c.stdIn.Write(p)
}

func (c *stdrwc) Close() error {
	return errors.Join(c.stdOut.Close(), c.stdIn.Close())
}

type Client struct {
	command    *exec.Cmd
	connection *jsonrpc2.Conn
}

func NewFromStreams(ctx context.Context, in io.WriteCloser, out io.ReadCloser) (*Client, error) {
	stream := jsonrpc2.NewBufferedStream(&stdrwc{stdIn: in, stdOut: out}, jsonrpc2.VSCodeObjectCodec{})
	connection := jsonrpc2.NewConn(ctx, stream, nil)
	defer connection.Close()

	client := &Client{
		connection: connection,
	}

	return client, nil
}

// New starts the plugin program at path and returns a ready (but not initialized) client.
// The context governs the lifetime of the process: cancelling it kills the plugin.
func New(ctx context.Context, path string, args []string) (*Client, error) {
	// start external plugin
	cmd := exec.CommandContext(ctx, path, args...)

	// capture pipes
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		stdout.Close()
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	client, err := NewFromStreams(ctx, stdin, stdout)
	if err != nil {
		return client, err
	}

	return client, nil
}

// Initialize sends the initialize request to the plugin and returns the result.
func (c *Client) Initialize(ctx context.Context, params *proto.InitializeParams) (*proto.InitializeResult, error) {
	result := new(proto.InitializeResult)
	if err := c.connection.Call(ctx, proto.MethodInitialize, params, result); err != nil {
		return nil, err
	}
	return result, nil
}

// Close the connection to the plugin.
func (c *Client) Close() error {
	return errors.Join(c.connection.Close())
}
