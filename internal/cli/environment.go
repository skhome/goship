package cli

import (
	"os"
	"sync"

	"charm.land/log/v2"
	"github.com/spf13/afero"
	"github.com/spf13/pflag"

	"github.com/skhome/goship/internal/config"
)

// EnvSettings describes all of the environment settings gathered from environment properties and command line flags.
type EnvSettings struct {
	workspaceDir string
	fs           afero.Fs

	configFile string
	config     *config.Config
	configOnce sync.Once

	logLevel LogLevelType
	logger   *log.Logger
	logOnce  sync.Once
}

type EnvOption func(*EnvSettings)

func WithConfigFile(filePath string) EnvOption {
	return func(s *EnvSettings) {
		s.configFile = filePath
	}
}

func WithConfig(cfg *config.Config) EnvOption {
	return func(s *EnvSettings) {
		s.config = cfg
	}
}

func WithFilesystem(fs afero.Fs) EnvOption {
	return func(s *EnvSettings) {
		s.fs = fs
	}
}

func WithWorkspaceDir(path string) EnvOption {
	return func(s *EnvSettings) {
		s.workspaceDir = path
	}
}

// New initializes and returns new environment settings.
func New(opts ...EnvOption) *EnvSettings {
	env := &EnvSettings{
		logLevel:     LogLevelType(log.InfoLevel),
		configFile:   os.Getenv("GOSHIP_CONFIG_FILE"),
		workspaceDir: os.Getenv("GOSHIP_WORKSPACE_DIR"),
		fs:           afero.NewOsFs(),
	}

	if env.workspaceDir == "" {
		if workingDir, err := os.Getwd(); err == nil {
			env.workspaceDir = workingDir
		}
	}

	for _, opt := range opts {
		opt(env)
	}

	return env
}

// AddFlags adds command line flags that allow the user to customize the environment.
func (s *EnvSettings) AddFlags(fs *pflag.FlagSet) {
	fs.StringVarP(&s.configFile, "config", "f", s.configFile, "Load configuration from file")
	fs.StringVar(&s.workspaceDir, "workspace", s.workspaceDir, "Set the workspace directory")
	fs.Var(&s.logLevel, "log-level", "Set the minimum log level (debug, info, warn, error)")
}

// Filesystem returns the filesystem configured on the environment settings.
func (s *EnvSettings) Filesystem() afero.Fs {
	return s.fs
}

// Workspace returns the workspace directory.
// All relative paths given are in relation to this directory.
func (s *EnvSettings) Workspace() string {
	return s.workspaceDir
}

// InitializeConfig loads and initializes the configuration from external file.
func (s *EnvSettings) InitializeConfig() error {
	var err error
	s.configOnce.Do(func() {
		if s.config, err = config.LoadConfiguration(s.fs, s.configFile); err != nil {
			s.config = nil
			return
		}
		s.config.ResolveDefaults()
		if err = s.config.Validate(); err != nil {
			s.config = nil
		}
	})
	return err
}

// Config returns the parsed and initialized configuration.
func (s *EnvSettings) Config() *config.Config {
	return s.config
}
