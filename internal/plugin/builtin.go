package plugin

import (
	"context"
	"net"

	"github.com/skhome/goship/api/plugin/server"
	"github.com/skhome/goship/internal/plugin/client"
)

func NewBuiltinPlugin(ctx context.Context, handler client.Handler, pluginHandler server.Handler) *Plugin {
	c := client.NewClient(handler)
	s := server.NewServer(pluginHandler)

	cc, sc := net.Pipe()
	c.Connect(ctx, cc)
	s.Connect(ctx, sc)

	return &Plugin{
		client: c,
		onClose: func() error {
			return s.Close()
		},
	}
}
