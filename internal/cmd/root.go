package cmd

import (
	"github.com/spf13/cobra"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/cmd/build"
)

type RootCommand struct {
	Command  *cobra.Command
	Settings *cli.EnvSettings
}

func NewRootCommand(basename string) *RootCommand {
	root := new(RootCommand)

	command := &cobra.Command{
		Use:               basename,
		Short:             "release management",
		Long:              "release management tool for publishing software",
		Args:              cobra.NoArgs,
		ValidArgsFunction: cobra.NoFileCompletions,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return root.Settings.Initialize(cmd.OutOrStdout())
		},
	}
	root.Command = command

	// initialize environment settings
	settings := cli.New()
	settings.AddFlags(command.PersistentFlags())
	root.Settings = settings

	// add commands
	command.AddCommand(build.NewBuildCommand(basename, settings))

	return &RootCommand{
		Command:  command,
		Settings: settings,
	}
}
