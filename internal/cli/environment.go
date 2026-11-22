package cli

import (
	"io"
	"os"
	"sync"

	"charm.land/log/v2"
	"github.com/spf13/afero"
	"github.com/spf13/pflag"

	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/plugin/builtin/golang"
)

// EnvSettings describes all of the environment settings gathered from environment properties and command line flags.
type EnvSettings struct {
	workspaceDir string
	fs           afero.Fs

	configFile string
	config     *config.Config

	pluginRegistry plugin.BuiltInPluginRegistry

	verbose bool
	logger  *log.Logger

	initOnce sync.Once
	initErr  error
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
	fs.BoolVar(&s.verbose, "verbose", s.verbose, "Enable verbose (debug) logging")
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

// IsVerbose reports whether verbose (debug) logging is enabled.
func (s *EnvSettings) IsVerbose() bool {
	return s.verbose
}

// Initialize performs the full initialization exactly once: it sets up the logger,
// the registry of built-in plugin handlers, and the configuration.
// Initialization stops at the first failing phase; the error is cached and
// returned unchanged by every subsequent call, which does not re-run initialization.
func (s *EnvSettings) Initialize(w io.Writer) error {
	s.initOnce.Do(func() {
		s.initializeLogging(w)
		if s.initErr = s.registerBuiltinPlugins(); s.initErr != nil {
			return
		}
		s.initErr = s.initializeConfig()
	})
	return s.initErr
}

// Config returns the parsed and initialized configuration.
func (s *EnvSettings) Config() *config.Config {
	return s.config
}

// PluginRegistry returns the initialized registry of built-in plugin handlers.
func (s *EnvSettings) PluginRegistry() plugin.BuiltInPluginRegistry {
	return s.pluginRegistry
}

// initializeConfig loads and initializes the configuration from an external file,
// unless a configuration was already provided through [WithConfig].
func (s *EnvSettings) initializeConfig() error {
	if s.config != nil {
		return nil
	}
	cfg, err := config.LoadConfiguration(s.fs, s.configFile)
	if err != nil {
		return err
	}
	cfg.ResolveDefaults()
	if err := cfg.Validate(); err != nil {
		return err
	}
	s.config = cfg
	return nil
}

// registerBuiltinPlugins initializes the registry of built-in plugin handlers.
func (s *EnvSettings) registerBuiltinPlugins() error {
	registry := make(plugin.BuiltInPluginRegistry)
	if err := registry.Register(golang.Name, golang.NewPluginHandler()); err != nil {
		return err
	}
	s.pluginRegistry = registry
	return nil
}
