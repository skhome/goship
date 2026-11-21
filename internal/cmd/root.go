package cmd

import (
	"github.com/spf13/cobra"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/cmd/build"
	"github.com/skhome/goship/internal/config"
)

type RootCommand struct {
	Command  *cobra.Command
	Settings *cli.EnvSettings
	Config   *config.Config
}

func NewRootCommand(basename string) *RootCommand {
	rootCommand := new(RootCommand)

	command := &cobra.Command{
		Use:               basename,
		Short:             "release management",
		Long:              "release management tool for publishing software",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			rootCommand.Settings.InitializeLogging(cmd.OutOrStdout())
			cfg, err := config.LoadConfiguration(rootCommand.Settings)
			if err != nil {
				return err
			}
			cfg.ResolveDefaults()
			rootCommand.Config = cfg
			return cfg.Validate()
		},
	}
	rootCommand.Command = command

	// initialize environment settings
	settings := cli.New()
	settings.AddFlags(command.PersistentFlags())
	rootCommand.Settings = settings

	// add commands
	command.AddCommand(build.NewBuildCommand(basename, settings))

	return &RootCommand{
		Command:  command,
		Settings: settings,
	}
}
