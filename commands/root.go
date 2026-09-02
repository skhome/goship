package commands

import (
	"github.com/skhome/gossip/commands/build"
	"github.com/spf13/cobra"
)

type RootCommand struct {
	Command *cobra.Command
	verbose bool
}

func NewRootCommand(basename string) *RootCommand {
	root := &RootCommand{
		Command: &cobra.Command{
			Use:               basename,
			Short:             "release management",
			Long:              "release management tool for publishing software",
			Args:              cobra.NoArgs,
			ValidArgsFunction: cobra.NoFileCompletions,
		},
	}

	root.Command.PersistentFlags().BoolVarP(&root.verbose, "verbose", "v", false, "enable verbose output")

	root.Command.AddCommand(build.NewBuildCommand(basename).Command)

	return root
}
