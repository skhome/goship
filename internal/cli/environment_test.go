package cli

import (
	"bytes"
	"context"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"charm.land/log/v2"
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
				assert.Equal(t, "/etc/goship.toml", got.configFile)
			},
		},
		{
			name: "empty by default",
			env:  nil,
			checkResult: func(t *testing.T, got *EnvSettings) {
				assert.Empty(t, got.configFile)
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

func TestInitializeLogging(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		logLevel    LogLevelType
		recordLevel slog.Level
		message     string
		shouldLog   bool
	}{
		{
			name:        "debug message is logged at debug level",
			logLevel:    LogLevelType(log.DebugLevel),
			recordLevel: slog.LevelDebug,
			message:     "hello debug",
			shouldLog:   true,
		},
		{
			name:        "info message is logged at info level",
			logLevel:    LogLevelType(log.InfoLevel),
			recordLevel: slog.LevelInfo,
			message:     "hello info",
			shouldLog:   true,
		},
		{
			name:        "debug message is suppressed at info level",
			logLevel:    LogLevelType(log.InfoLevel),
			recordLevel: slog.LevelDebug,
			message:     "suppressed debug",
			shouldLog:   false,
		},
		{
			name:        "warn message is logged at info level",
			logLevel:    LogLevelType(log.InfoLevel),
			recordLevel: slog.LevelWarn,
			message:     "hello warn",
			shouldLog:   true,
		},
		{
			name:        "info message is suppressed at warn level",
			logLevel:    LogLevelType(log.WarnLevel),
			recordLevel: slog.LevelInfo,
			message:     "suppressed info",
			shouldLog:   false,
		},
		{
			name:        "warn message is logged at warn level",
			logLevel:    LogLevelType(log.WarnLevel),
			recordLevel: slog.LevelWarn,
			message:     "hello warn",
			shouldLog:   true,
		},
		{
			name:        "error message is logged at error level",
			logLevel:    LogLevelType(log.ErrorLevel),
			recordLevel: slog.LevelError,
			message:     "hello error",
			shouldLog:   true,
		},
		{
			name:        "warn message is suppressed at error level",
			logLevel:    LogLevelType(log.ErrorLevel),
			recordLevel: slog.LevelWarn,
			message:     "suppressed warn",
			shouldLog:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := New(WithConfig(&config.Config{}))
			env.logLevel = tt.logLevel

			buf := new(bytes.Buffer)
			env.initializeLogging(buf)

			require.NotNil(t, env.logger, "logger should be set")
			slogLogger := env.Logger()
			require.NotNil(t, slogLogger, "slog logger should be set")

			slogLogger.Log(context.Background(), tt.recordLevel, tt.message)
			output := buf.String()
			assert.Equal(t, tt.shouldLog, strings.Contains(output, tt.message))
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
				registry := settings.PluginRegistry()
				require.NotNil(t, registry, "registry should be set")
				require.NotEmpty(t, registry, "registry should not be empty")
				_, err := registry.Handler(golang.Name)
				require.NoError(t, err, "golang plugin should be registered")
			},
		},
		{
			name: "registry is a map type",
			checkResult: func(t *testing.T, settings *EnvSettings) {
				registry := settings.PluginRegistry()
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
		opts        []EnvOption
		files       map[string]string
		checkResult func(t *testing.T, settings *EnvSettings)
		checkError  func(t *testing.T, err error)
	}{
		{
			name: "preserves existing config",
			opts: []EnvOption{
				WithConfig(&config.Config{
					Version: 1,
					DistDir: "dist",
				}),
			},
			checkResult: func(t *testing.T, settings *EnvSettings) {
				cfg := settings.Config()
				require.NotNil(t, cfg, "config should be preserved")
				assert.Equal(t, 1, cfg.Version)
				assert.Equal(t, "dist", cfg.DistDir)
			},
		},
		{
			name: "resolves defaults for loaded config",
			files: map[string]string{
				".goship.yaml": "version: 1",
			},
			checkResult: func(t *testing.T, settings *EnvSettings) {
				cfg := settings.Config()
				require.NotNil(t, cfg, "config should be loaded")
				assert.Equal(t, 1, cfg.Version)
				assert.Equal(t, "dist", cfg.DistDir, "defaults should be resolved")
			},
		},
		{
			name: "explicit config file is used",
			opts: []EnvOption{
				WithConfigFile("custom.yaml"),
			},
			files: map[string]string{
				"custom.yaml":  "version: 1",
				".goship.yaml": "version: 2",
			},
			checkResult: func(t *testing.T, settings *EnvSettings) {
				cfg := settings.Config()
				require.NotNil(t, cfg, "config should be loaded")
				assert.Equal(t, 1, cfg.Version, "explicit file should be used")
			},
		},
		{
			name:  "missing config file is an error",
			files: nil,
			checkError: func(t *testing.T, err error) {
				var missingErr config.MissingConfigurationFileError
				require.ErrorAs(t, err, &missingErr)
			},
		},
		{
			name: "invalid config is caught",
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

			tt.opts = append(tt.opts, WithFilesystem(fs))
			env := New(tt.opts...)
			err := env.initializeConfig()

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
				tt.checkResult(t, env)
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
				assert.Equal(t, "path/to/config.yaml", settings.configFile)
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
				assert.Equal(t, "path/to/workspace", settings.workspaceDir)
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
