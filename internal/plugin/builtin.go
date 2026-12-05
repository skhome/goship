package plugin

import (
	"context"
	"log/slog"
	"net"

	"github.com/skhome/goship/api/plugin/server"
	"github.com/skhome/goship/internal/plugin/client"
)

// PluginAlreadyRegisteredError is returned when a plugin with the same name is already registered in the registry.
type PluginAlreadyRegisteredError string

func (e PluginAlreadyRegisteredError) Error() string {
	return "plugin already registered: " + string(e)
}

// PluginUnknownError is returned when a plugin with the given name is not found in the registry.
type PluginUnknownError string

func (e PluginUnknownError) Error() string {
	return "plugin unknown: " + string(e)
}

// BuiltInPluginRegistry is a registry for built-in plugins,
// mapping plugin names to their corresponding plugin handlers.
type BuiltInPluginRegistry map[string]server.Handler

// Register a new built-in plugin handler with the given name in the registry.
func (r BuiltInPluginRegistry) Register(name string, handler server.Handler) error {
	if _, ok := r[name]; ok {
		return PluginAlreadyRegisteredError(name)
	}
	r[name] = handler
	return nil
}

// Unregister removes a built-in plugin handler with the given name from the registry.
func (r BuiltInPluginRegistry) Unregister(name string) error {
	if _, ok := r[name]; !ok {
		return PluginUnknownError(name)
	}
	delete(r, name)
	return nil
}

// Handler retrieves a built-in plugin handler by name from the registry.
func (r BuiltInPluginRegistry) Handler(name string) (server.Handler, error) {
	handler, ok := r[name]
	if !ok {
		return nil, PluginUnknownError(name)
	}
	return handler, nil
}

// NewBuiltinPlugin creates a new built-in plugin by establishing a connection between the client and server handlers.
func NewBuiltinPlugin(ctx context.Context, config any, project string, pluginHandler server.Handler, logger *slog.Logger) *Plugin {
	s := server.NewServer(pluginHandler)

	onClose := func() error { return s.Close() }
	p := newPlugin(config, project, onClose, logger)

	c := client.NewClient(p, client.WithLogger(logger))
	p.client = c

	cc, sc := net.Pipe()
	c.Connect(ctx, cc)
	s.Connect(ctx, sc)

	return p
}
