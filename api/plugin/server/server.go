package server

import "github.com/sourcegraph/jsonrpc2"

type Server struct {
	conn    *jsonrpc2.Conn
	handler Handler
}

func NewServer(handler Handler) *Server {
	return &Server{handler: handler}
}
