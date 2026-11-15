package cli

import (
	"os"

	"github.com/spf13/pflag"
)

// EnvSettings describes all of the environment settings gathered from environment properties and command line flags.
type EnvSettings struct {
	// ConfigFile is the location of the gohip configuration file.
	ConfigFile string
	// WorkspaceDir is the location of the workspace directory.
	WorkspaceDir string
}

// New initializes and returns new environment settings.
func New() *EnvSettings {
	env := &EnvSettings{
		ConfigFile: os.Getenv("GOSHIP_CONFIG_FILE"),
	}

	if os.Getenv("GOSHIP_WORKSPACE_DIR") != "" {
		env.WorkspaceDir = os.Getenv("GOSHIP_WORKSPACE_DIR")
	} else if workingDir, err := os.Getwd(); err == nil {
		env.WorkspaceDir = workingDir
	}

	return env
}

func (s *EnvSettings) AddFlags(fs *pflag.FlagSet) {
	fs.StringVarP(&s.ConfigFile, "config", "f", "", "Load configuration from file")
	fs.StringVar(&s.WorkspaceDir, "workspace", "", "Set the workspace directory")
}
