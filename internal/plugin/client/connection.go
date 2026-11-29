package client

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/skhome/goship/api/plugin/stdio"
)

func (c *Client) ConnectStream(ctx context.Context, in io.ReadCloser, out io.WriteCloser) {
	c.conn = c.newStreamConnection(ctx, stdio.NewStream(in, out))
}

func (c *Client) Connect(ctx context.Context, stream io.ReadWriteCloser) {
	c.conn = c.newStreamConnection(ctx, stream)
}

func (c *Client) Close() error {
	if c.conn == nil {
		return ErrNotConnected
	}
	return c.conn.Close()
}

func (c *Client) newStreamConnection(ctx context.Context, stream io.ReadWriteCloser) *jsonrpc2.Conn {
	h := c.newHandler()
	l := &debugLogger{c.log}
	bs := jsonrpc2.NewBufferedStream(stream, jsonrpc2.VSCodeObjectCodec{})
	return jsonrpc2.NewConn(ctx, bs, h, jsonrpc2.LogMessages(l))
}

type debugLogger struct {
	*slog.Logger
}

var _ jsonrpc2.Logger = (*debugLogger)(nil)

func (l *debugLogger) Printf(format string, v ...any) {
	l.Debug(fmt.Sprintf(format, v...)) //nolint:sloglint // message is dynamic by design (jsonrpc2 Printf shim)
}
