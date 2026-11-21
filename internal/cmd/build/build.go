package build

import (
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/skhome/goship/internal/cli"
)

var (
	description string
	examples    string
)

type Command struct {
	settings *cli.EnvSettings
}

func NewBuildCommand(_ string, settings *cli.EnvSettings) *cobra.Command {
	build := &Command{
		settings: settings,
	}

	command := &cobra.Command{
		Use:     "build",
		Short:   "Build the project",
		Long:    description,
		Example: examples,
		RunE: func(_ *cobra.Command, _ []string) error {
			return build.Run()
		},
	}
	return command
}

func (c *Command) Run() error {
	log := c.settings.Logger()
	log.Debug("debug message", slog.String("key", "value"))
	log.Info("info message", slog.String("key", "value"))
	log.Warn("warn message", slog.String("key", "value"))
	log.Error("error message", slog.String("key", "value"))
	return nil
}
