package cli

import (
	"cmp"
	"io"
	"os"
	"sync"

	"charm.land/log/v2"
	"github.com/spf13/afero"
	"github.com/spf13/pflag"

	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/plugin/builtin/git"
	"github.com/skhome/goship/internal/plugin/builtin/golang"
)

// EnvSettings describes all of the environment settings gathered from environment properties and command line flags.
type EnvSettings struct {
	Workspace string
	Fs        afero.Fs

	ConfigFile string
	Config     *config.Config

	CurrentVersion  string
	PreviousVersion string

	Clean       bool
	Snapshot    bool
	Parallelism int

	PluginRegistry plugin.BuiltInPluginRegistry

	verbose bool
	log     *log.Logger

	initOnce sync.Once
	initErr  error
}

// New initializes and returns new environment settings.
func New() *EnvSettings {
	env := &EnvSettings{
		Workspace:       cmp.Or(os.Getenv("GOSHIP_WORKSPACE_DIR"), defaultWorkspace()),
		ConfigFile:      os.Getenv("GOSHIP_CONFIG_FILE"),
		CurrentVersion:  os.Getenv("GOSHIP_CURRENT_VERSION"),
		PreviousVersion: os.Getenv("GOSHIP_PREVIOUS_VERSION"),

		Fs: afero.NewOsFs(),
	}

	return env
}

// AddFlags adds command line flags that allow the user to customize the environment.
func (s *EnvSettings) AddFlags(fs *pflag.FlagSet) {
	fs.StringVarP(&s.ConfigFile, "config", "f", s.ConfigFile, "Load configuration from file")
	fs.StringVar(&s.Workspace, "workspace", s.Workspace, "Set the workspace directory")
	fs.BoolVar(&s.verbose, "verbose", s.verbose, "Enable verbose (debug) logging")
}

func (s *EnvSettings) AddBuildFlags(fs *pflag.FlagSet) {
	fs.BoolVar(&s.Clean, "clean", s.Clean, "Removes 'dist' directory before building")
	fs.BoolVar(&s.Snapshot, "snapshot", s.Snapshot, "Create an unversioned snapshot build and skip all validation")
	fs.IntVar(&s.Parallelism, "parallelism", s.Parallelism, "Maximum number of parallel workers to use for building artifacts")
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

// initializeConfig loads and initializes the configuration from an external file,
// unless a configuration was already provided through [WithConfig].
func (s *EnvSettings) initializeConfig() error {
	if s.Config != nil {
		return nil
	}
	cfg, err := config.LoadConfiguration(s.Fs, s.ConfigFile)
	if err != nil {
		return err
	}
	cfg.ResolveDefaults(s.Workspace)
	if err := cfg.Validate(); err != nil {
		return err
	}
	s.Config = cfg
	return nil
}

// registerBuiltinPlugins initializes the registry of built-in plugin handlers.
func (s *EnvSettings) registerBuiltinPlugins() error {
	registry := make(plugin.BuiltInPluginRegistry)
	if err := registry.Register(golang.Name, golang.NewPluginHandler(s.Fs)); err != nil {
		return err
	}
	if err := registry.Register(git.Name, git.NewPluginHandler(s.Fs)); err != nil {
		return err
	}
	s.PluginRegistry = registry
	return nil
}

func defaultWorkspace() string {
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}
