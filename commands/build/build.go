package build

import "github.com/spf13/cobra"

var (
	description string
	examples    string
)

type Command struct {
	Command *cobra.Command
}

func NewBuildCommand(basename string) *Command {
	build := &Command{}
	command := &cobra.Command{
		Use:     "build",
		Short:   "Build the project",
		Long:    description,
		Example: examples,
		RunE: func(cmd *cobra.Command, args []string) error {
			return build.Run()
		},
	}
	build.Command = command
	return build
}

func (c *Command) Run() error {
	return nil
}
