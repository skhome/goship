package cli

import (
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/plugin/builtin/golang"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name        string
		env         map[string]string
		checkResult func(t *testing.T, got *EnvSettings)
	}{
		{
			name: "reads config file from env",
			env:  map[string]string{"GOSHIP_CONFIG_FILE": "/etc/goship.toml"},
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Equal(t, "/etc/goship.toml", got.ConfigFile)
			},
		},
		{
			name: "empty by default",
			env:  nil,
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Empty(t, got.ConfigFile)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for key, value := range test.env {
				t.Setenv(key, value)
			}

			test.checkResult(t, New())
		})
	}
}

func TestRegisterBuiltinPlugins(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		checkResult func(t *testing.T, settings *EnvSettings)
	}{
		{
			name: "golang plugin is registered",
			checkResult: func(t *testing.T, settings *EnvSettings) {
				registry := settings.PluginRegistry
				require.NotNil(t, registry, "registry should be set")
				require.NotEmpty(t, registry, "registry should not be empty")
				_, err := registry.Handler(golang.Name)
				require.NoError(t, err, "golang plugin should be registered")
			},
		},
		{
			name: "registry is a map type",
			checkResult: func(t *testing.T, settings *EnvSettings) {
				registry := settings.PluginRegistry
				assert.IsType(t, plugin.BuiltInPluginRegistry{}, registry, "should be BuiltInPluginRegistry")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := New()
			err := env.registerBuiltinPlugins()
			require.NoError(t, err)

			tt.checkResult(t, env)
		})
	}
}

func TestInitializeConfig(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		files       map[string]string
		setup       func(settings *EnvSettings)
		checkResult func(t *testing.T, settings *EnvSettings)
		checkError  func(t *testing.T, err error)
	}{
		{
			name: "preserves existing",
			setup: func(settings *EnvSettings) {
				settings.Config = &config.Config{
					Version: 1,
					DistDir: "dist",
				}
			},
			checkResult: func(t *testing.T, settings *EnvSettings) {
				cfg := settings.Config
				require.NotNil(t, cfg, "config should be preserved")
				assert.Equal(t, 1, cfg.Version)
				assert.Equal(t, "dist", cfg.DistDir)
			},
		},
		{
			name: "resolves defaults",
			files: map[string]string{
				".goship.yaml": "version: 1",
			},
			checkResult: func(t *testing.T, settings *EnvSettings) {
				cfg := settings.Config
				require.NotNil(t, cfg, "config should be loaded")
				assert.Equal(t, 1, cfg.Version)
				assert.Equal(t, "dist", cfg.DistDir, "defaults should be resolved")
			},
		},
		{
			name: "explicit config file",
			setup: func(settings *EnvSettings) {
				settings.ConfigFile = "custom.yaml"
			},
			files: map[string]string{
				"custom.yaml":  "version: 1",
				".goship.yaml": "version: 2",
			},
			checkResult: func(t *testing.T, settings *EnvSettings) {
				cfg := settings.Config
				require.NotNil(t, cfg, "config should be loaded")
				assert.Equal(t, 1, cfg.Version, "explicit file should be used")
			},
		},
		{
			name: "missing config file",
			checkError: func(t *testing.T, err error) {
				var missingErr config.MissingConfigurationFileError
				require.ErrorAs(t, err, &missingErr)
			},
		},
		{
			name: "invalid config version",
			files: map[string]string{
				".goship.yaml": "version: 99",
			},
			checkError: func(t *testing.T, err error) {
				var versionErr config.UnsupportedVersionError
				require.ErrorAs(t, err, &versionErr)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fs := afero.NewMemMapFs()
			for name, content := range tt.files {
				path, err := filepath.Abs(name)
				require.NoError(t, err)
				file, err := fs.Create(path)
				require.NoError(t, err)
				_, err = file.WriteString(content)
				require.NoError(t, err)
				err = file.Close()
				require.NoError(t, err)
			}

			settings := New()
			settings.Fs = fs
			if tt.setup != nil {
				tt.setup(settings)
			}

			err := settings.initializeConfig()

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, settings)
			}
		})
	}
}

func TestAddFlags(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		checkResult func(t *testing.T, settings *EnvSettings, fs *pflag.FlagSet)
		checkError  func(t *testing.T, err error)
	}{
		{
			name: "register config-file",
			args: []string{"--config", "path/to/config.yaml"},
			checkResult: func(t *testing.T, settings *EnvSettings, fs *pflag.FlagSet) {
				// assert flag setup
				flag := fs.Lookup("config")
				require.NotNil(t, flag, "should have registered config flag")
				assert.Equal(t, "f", flag.Shorthand, "should have -f shorthand")
				// assert actual flag parsing
				assert.Equal(t, "path/to/config.yaml", settings.ConfigFile)
			},
		},
		{
			name: "register workspace",
			args: []string{"--workspace", "path/to/workspace"},
			checkResult: func(t *testing.T, settings *EnvSettings, fs *pflag.FlagSet) {
				// assert flag setup
				flag := fs.Lookup("workspace")
				require.NotNil(t, flag, "should have registered workspace flag")
				assert.Empty(t, flag.Shorthand, "should have no shorthand")
				// assert actual flag parsing
				assert.Equal(t, "path/to/workspace", settings.Workspace)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			settings := New()
			fs := pflag.NewFlagSet("test", pflag.ContinueOnError)

			settings.AddFlags(fs)

			err := fs.Parse(tt.args)
			require.NoError(t, err)

			tt.checkResult(t, settings, fs)
		})
	}
}
