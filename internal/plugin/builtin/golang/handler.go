package golang

import (
	"context"
	"path/filepath"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/spf13/afero"

	"github.com/skhome/goship/api/plugin/protocol"
)

const Name = "go"

type Plugin struct {
	fs        afero.Fs
	workspace string
}

// NewPluginHandler creates a new protocol.Handler for the Go plugin.
func NewPluginHandler(fs afero.Fs) *protocol.Handler {
	p := &Plugin{fs: fs}

	return &protocol.Handler{
		// lifecycle messages
		Initialize: p.Initialize,
		Shutdown:   p.Shutdown,
		Exit:       p.Exit,
		// build
		Build: p.Build,
	}
}

// Initialize handles the `initialize` message for the plugin.
func (p *Plugin) Initialize(_ context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	workspace, err := resolveAndValidateDirectory(p.fs, "workspace", params.WorkspacePath)
	if err != nil {
		return nil, err
	}
	p.workspace = workspace

	return &protocol.InitializeResult{
		PluginInfo: &protocol.PluginInfo{
			Name: Name,
		},
		Capabilities: protocol.PluginCapabilities{
			BuildProvider: true,
		},
	}, nil
}

// Shutdown handles the `shutdown` message for the plugin.
func (p *Plugin) Shutdown(_ context.Context) error {
	return nil
}

// Exit handles the `exit` notification for the plugin.
func (p *Plugin) Exit(_ context.Context) {
}

// Build handles the `build/build` message for the plugin.
// TODO: implement actual compilation into params.DistDir.
func (p *Plugin) Build(_ context.Context, _ *protocol.BuildParams) (*protocol.BuildResult, error) {
	return &protocol.BuildResult{}, nil
}

// resolveAndValidateDirectory reports a protocol error unless path is an existing directory on the given filesystem.
// The name is used to identify the validated path in the error messages.
func resolveAndValidateDirectory(fs afero.Fs, name, path string) (string, error) {
	if path == "" {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "missing "+name+" path", nil)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid "+name+" path", err.Error())
	}

	exists, err := afero.Exists(fs, absPath)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid "+name+" path", err.Error())
	}
	if !exists {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, name+" path doesn't exist", nil)
	}

	isDir, err := afero.IsDir(fs, absPath)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid "+name+" path", err.Error())
	}
	if !isDir {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, name+" path is not a directory", nil)
	}

	return absPath, nil
}
