package build

import "github.com/spf13/cobra"

var (
	description string
	examples    string
)

type Command struct {
	Command *cobra.Command
}

func NewBuildCommand(_ string) *Command {
	build := &Command{}
	command := &cobra.Command{
		Use:     "build",
		Short:   "Build the project",
		Long:    description,
		Example: examples,
		RunE: func(_ *cobra.Command, _ []string) error {
			return build.Run()
		},
	}
	build.Command = command
	return build
}

func (c *Command) Run() error {
	return nil
}
