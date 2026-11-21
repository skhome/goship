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

var builtinPlugins = make(BuiltInPluginRegistry)

// Register a new built-in plugin handler with the given name in the registry.
func Register(name string, handler server.Handler) error {
	if _, ok := builtinPlugins[name]; ok {
		return PluginAlreadyRegisteredError(name)
	}
	builtinPlugins[name] = handler
	return nil
}

// Unregister removes a built-in plugin handler with the given name from the registry.
func Unregister(name string) error {
	if _, ok := builtinPlugins[name]; !ok {
		return PluginUnknownError(name)
	}
	delete(builtinPlugins, name)
	return nil
}

// GetBuiltinPluginHandler retrieves a built-in plugin handler by name from the registry.
func GetBuiltinPluginHandler(name string) (server.Handler, error) {
	handler, ok := builtinPlugins[name]
	if !ok {
		return nil, PluginUnknownError(name)
	}
	return handler, nil
}

// NewBuiltinPlugin creates a new built-in plugin by establishing a connection between the client and server handlers.
func NewBuiltinPlugin(ctx context.Context, config any, handler client.Handler, pluginHandler server.Handler, logger *slog.Logger) *Plugin {
	c := client.NewClient(handler, client.WithLogger(logger))
	s := server.NewServer(pluginHandler)

	cc, sc := net.Pipe()
	c.Connect(ctx, cc)
	s.Connect(ctx, sc)

	return New(c, config, func() error {
		return s.Close()
	}, logger)
}
