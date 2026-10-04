package server

import (
	"context"
	"os"

	"github.com/skhome/gossip/api/plugin/stdio"
)

func (s *Server) ServeStdio(ctx context.Context) {
	s.ServeStream(ctx, stdio.NewStream(os.Stdin, os.Stdout))
}
