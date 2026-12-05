package server

import (
	"context"
	"io"

	"github.com/sourcegraph/jsonrpc2"

	"github.com/skhome/goship/api/plugin/protocol"
)

func (s *Server) Connect(ctx context.Context, stream io.ReadWriteCloser) {
	s.conn = s.newStreamConnection(ctx, stream)
}

func (s *Server) Close() error {
	return s.conn.Close()
}

func (s *Server) ServeStream(ctx context.Context, stream io.ReadWriteCloser) {
	s.conn = s.newStreamConnection(ctx, stream)
	<-s.conn.DisconnectNotify()
}

func (s *Server) newStreamConnection(
	ctx context.Context,
	stream io.ReadWriteCloser,
) *jsonrpc2.Conn {
	h := s.newHandler()
	bs := jsonrpc2.NewBufferedStream(stream, jsonrpc2.VSCodeObjectCodec{})
	conn := jsonrpc2.NewConn(ctx, bs, h)

	if notifiable, ok := s.handler.(interface {
		SetNotifier(notifier protocol.NotifierFunc)
	}); ok {
		notifiable.SetNotifier(func(_ context.Context, method string, params any) error {
			return conn.Notify(context.Background(), method, params)
		})
	}
	return conn
}
