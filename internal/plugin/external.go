package plugin

import (
	"context"
	"os/exec"

	"github.com/skhome/goship/internal/plugin/client"
)

// NewExternalPlugin starts a plugin program at path and returns a plugin client.
// The context governs the lifetime of the process: canceling it kills the plugin.
func NewExternalPlugin(ctx context.Context, handler client.Handler, path string, args []string) (*Plugin, error) {
	// setup external plugin
	cmd := exec.CommandContext(ctx, path, args...)

	// capture standard pipes
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		_ = stdout.Close()
		return nil, err
	}

	// start plugin process
	if err := cmd.Start(); err != nil {
		return nil, err
	}

	c := client.NewClient(handler)
	c.ConnectStream(ctx, stdout, stdin)

	return &Plugin{
		client: c,
		onClose: func() error {
			return cmd.Process.Kill()
		},
	}, nil
}
