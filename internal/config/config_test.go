package config_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/config"
)

func TestResolveDefaults(t *testing.T) {
	tests := []struct {
		name        string
		config      *config.Config
		checkResult func(t *testing.T, conf *config.Config)
	}{
		{
			name:   "blank config gets version, dist dir and project name",
			config: &config.Config{},
			checkResult: func(t *testing.T, conf *config.Config) {
				assert.Equal(t, 1, conf.Version)
				assert.Equal(t, "dist", conf.DistDir)
				assert.Equal(t, "workspace", conf.Project)
			},
		},
		{
			name: "explicit values are preserved",
			config: &config.Config{
				Version: 1,
				Project: "myapp",
				DistDir: "out",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				assert.Equal(t, 1, conf.Version)
				assert.Equal(t, "myapp", conf.Project)
				assert.Equal(t, "out", conf.DistDir)
			},
		},
		{
			name:   "relative dist dir is cleaned",
			config: &config.Config{Version: 1, DistDir: "./out//"},
			checkResult: func(t *testing.T, conf *config.Config) {
				assert.Equal(t, "out", conf.DistDir)
			},
		},
		{
			name:   "absolute dist dir is cleaned",
			config: &config.Config{Version: 1, DistDir: "/build//"},
			checkResult: func(t *testing.T, conf *config.Config) {
				assert.Equal(t, "/build", conf.DistDir)
			},
		},
		{
			name: "external plugin command is cleaned",
			config: &config.Config{
				Version: 1,
				Plugins: []config.PluginConfig{
					{
						Name: "go",
						External: &config.ExternalPluginConfig{
							Command: "./bin//tool",
							Args:    []string{"-v"},
							Env:     map[string]string{"FOO": "bar"},
						},
						Extra: map[string]any{"id": "tool"},
					},
				},
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				plugin := conf.Plugins[0]
				require.NotNil(t, plugin.External)
				assert.Equal(t, "bin/tool", plugin.External.Command)
				assert.Equal(t, []string{"-v"}, plugin.External.Args)
				assert.Equal(t, map[string]string{"FOO": "bar"}, plugin.External.Env)
				assert.Equal(t, map[string]any{"id": "tool"}, plugin.Extra)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.config.ResolveDefaults("/workspace")
			if tt.checkResult != nil {
				tt.checkResult(t, tt.config)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name        string
		config      *config.Config
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, conf *config.Config)
	}{
		{
			name:   "valid config produces no error",
			config: &config.Config{Version: 1, DistDir: "dist"},
		},
		{
			name:   "unsupported version is reported",
			config: &config.Config{Version: 2, DistDir: "dist"},
			checkError: func(t *testing.T, err error) {
				var versionErr config.UnsupportedVersionError
				require.ErrorAs(t, err, &versionErr)
			},
		},
		{
			name:   "dist dir with invalid syntax is reported",
			config: &config.Config{Version: 1, DistDir: "./out//"},
			checkError: func(t *testing.T, err error) {
				var validationErr config.ValidationError
				require.ErrorAs(t, err, &validationErr)
				assert.Equal(t, []string{"dist"}, validationErr.Field)
			},
		},
		{
			name: "missing plugin name and missing external command are merged",
			config: &config.Config{
				Version: 1,
				Plugins: []config.PluginConfig{
					{External: &config.ExternalPluginConfig{}},
					{Name: "no-external"},
				},
			},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "plugins[0].name: required")
				require.ErrorContains(t, err, "plugins[0].external.command: required")
			},
		},
		{
			name:   "config is valid after resolving defaults",
			config: &config.Config{DistDir: "./out//"},
			checkResult: func(t *testing.T, conf *config.Config) {
				conf.ResolveDefaults("/workspace")
				require.NoError(t, conf.Validate())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.config.Validate()
			switch {
			case tt.checkError != nil:
				tt.checkError(t, err)
			case tt.checkResult != nil:
				tt.checkResult(t, tt.config)
			default:
				require.NoError(t, err)
			}
		})
	}

	t.Run("external plugin path is built from the passed prefix", func(t *testing.T) {
		t.Parallel()

		pluginCfg := config.PluginConfig{External: &config.ExternalPluginConfig{}}
		err := pluginCfg.Validate("plugins", "0")
		require.Error(t, err)
		assert.ErrorContains(t, err, "plugins.0.external.command: required")
	})
}
