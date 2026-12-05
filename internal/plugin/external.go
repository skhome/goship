package plugin

import (
	"context"
	"log/slog"
	"os/exec"
	"time"

	"github.com/skhome/goship/internal/plugin/client"
)

// exitGraceTimeout is how long a plugin gets to terminate on its own
// after close before it is killed.
const exitGraceTimeout = 5 * time.Second

// NewExternalPlugin starts a plugin program at path and returns a plugin client.
// The context governs the lifetime of the process: canceling it kills the plugin.
func NewExternalPlugin(ctx context.Context, config any, project, path string, args []string, logger *slog.Logger) (*Plugin, error) {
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

	// reap the process when it terminates
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		close(done)
	}()

	p := newPlugin(config, project, nil, logger)
	c := client.NewClient(p, client.WithLogger(logger))
	p.client = c
	c.ConnectStream(ctx, stdout, stdin)

	p.onClose = func() error {
		select {
		// plugin terminated on its own, which is the expected result of a clean shutdown
		case waitErr := <-done:
			if waitErr != nil {
				p.log.WarnContext(ctx, "external plugin exited with error", slog.String("error", waitErr.Error()))
			}
			return nil
		// plugin did not terminate in time, so we kill it
		case <-time.After(exitGraceTimeout):
			killErr := cmd.Process.Kill()
			p.log.WarnContext(ctx, "external plugin did not exit in time and was killed", slog.String("error", killErr.Error()))
			return killErr
		}
	}

	return p, nil
}
