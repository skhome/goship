package build

import (
	"context"
	_ "embed"
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/pipeline"
)

//go:embed description.txt
var description string

//go:embed examples.txt
var examples string

type Command struct {
	settings *cli.EnvSettings
	log      *slog.Logger
	clean    bool
}

func NewBuildCommand(_ string, settings *cli.EnvSettings) *cobra.Command {
	build := &Command{
		settings: settings,
		clean:    false,
	}

	command := &cobra.Command{
		Use:     "build",
		Short:   "Build the project",
		Long:    description,
		Example: examples,
		PreRun: func(_ *cobra.Command, _ []string) {
			build.Configure()
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return build.Run(cmd.Context())
		},
	}

	command.Flags().BoolVar(&build.clean, "clean", build.clean, "Removes the 'dist' directory before building")

	return command
}

func (c *Command) Configure() {
	c.log = c.settings.Logger()
}

func (c *Command) Run(ctx context.Context) error {
	// create a new pipeline with all steps needed for the build
	pl, err := pipeline.NewBuildPipeline(ctx, c.settings, c.clean)
	if err != nil {
		return fmt.Errorf("failed to create pipeline: %w", err)
	}

	// ensure lifecycle
	if err := pl.Initialize(ctx); err != nil {
		return fmt.Errorf("failed to initialize pipeline: %w", err)
	}
	defer func() {
		if err := pl.Shutdown(ctx); err != nil {
			c.log.WarnContext(ctx, "pipeline shutdown failed", slog.String("error", err.Error()))
		}
	}()

	// run pipeline
	if err := pl.Run(ctx); err != nil {
		return err
	}

	return nil
}
