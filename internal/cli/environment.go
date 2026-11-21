package cli

import (
	"os"
	"sync"

	"charm.land/log/v2"
	"github.com/spf13/afero"
	"github.com/spf13/pflag"
)

// EnvSettings describes all of the environment settings gathered from environment properties and command line flags.
type EnvSettings struct {
	// ConfigFile is the location of the gohip configuration file.
	ConfigFile string
	// WorkspaceDir is the location of the workspace directory.
	WorkspaceDir string
	// LogLevel is the minimum log level emitted by Logger.
	LogLevel LogLevelType
	// Fs is the filesystem used for workspace operations.
	Fs afero.Fs

	logger  *log.Logger
	logOnce sync.Once
}

// New initializes and returns new environment settings.
func New() *EnvSettings {
	env := &EnvSettings{
		LogLevel:     LogLevelType(log.InfoLevel),
		ConfigFile:   os.Getenv("GOSHIP_CONFIG_FILE"),
		WorkspaceDir: os.Getenv("GOSHIP_WORKSPACE_DIR"),
		Fs:           afero.NewOsFs(),
	}

	if env.WorkspaceDir == "" {
		if workingDir, err := os.Getwd(); err == nil {
			env.WorkspaceDir = workingDir
		}
	}

	return env
}

// Filesystem returns the filesystem configured on the environment settings.
func (s *EnvSettings) Filesystem() afero.Fs {
	return s.Fs
}

func (s *EnvSettings) AddFlags(fs *pflag.FlagSet) {
	fs.StringVarP(&s.ConfigFile, "config", "f", s.ConfigFile, "Load configuration from file")
	fs.StringVar(&s.WorkspaceDir, "workspace", s.WorkspaceDir, "Set the workspace directory")
	fs.Var(&s.LogLevel, "log-level", "Set the minimum log level (debug, info, warn, error)")
}
