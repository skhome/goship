package cli

import (
	"os"

	"github.com/spf13/pflag"
)

// EnvSettings describes all of the environment settings gathered from environment properties and command line flags.
type EnvSettings struct {
	// ConfigFile is the location of the gohip configuration file.
	ConfigFile string
}

// New initializes and returns new environment settings.
func New() *EnvSettings {
	env := &EnvSettings{
		ConfigFile: os.Getenv("GOSHIP_CONFIG_FILE"),
	}
	return env
}

func (s *EnvSettings) AddFlags(fs *pflag.FlagSet) {
	fs.StringVarP(&s.ConfigFile, "config", "f", "", "Load configuration from file")
}
