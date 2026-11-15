package config_test

import (
	"path/filepath"
	"testing"

	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
)

func TestLoadConfiguration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		settings    *cli.EnvSettings
		files       map[string]string
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, conf *config.Config)
	}{
		{
			name:     "default yaml file",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.yaml": "version: 1",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "default yml file",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.yml": "version: 1",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "default toml file",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.toml": "version = 1",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "yaml has precedence over yml",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.yaml": "version: 1",
				".goship.yml":  "version: 2",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "yml has precedence over toml",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.yml":  "version: 1",
				".goship.toml": "version = 2",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "yaml has precedence over toml",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.yaml": "version: 1",
				".goship.toml": "version = 2",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "yaml wins when all extensions exist",
			settings: &cli.EnvSettings{},
			files: map[string]string{
				".goship.yaml": "version: 1",
				".goship.yml":  "version: 2",
				".goship.toml": "version = 3",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "missing default config file",
			settings: &cli.EnvSettings{},
			files:    nil,
			checkError: func(t *testing.T, err error) {
				var missingErr config.MissingConfigurationFileError
				require.ErrorAs(t, err, &missingErr)
			},
		},
		{
			name:     "missing explicitly given config file",
			settings: &cli.EnvSettings{ConfigFile: "does-not-exist.yaml"},
			files:    nil,
			checkError: func(t *testing.T, err error) {
				var missingErr config.MissingConfigurationFileError
				require.ErrorAs(t, err, &missingErr)
			},
		},
		{
			name:     "explicit config file takes precedence over default names",
			settings: &cli.EnvSettings{ConfigFile: "my-goship.yaml"},
			files: map[string]string{
				"my-goship.yaml": "version: 1",
				".goship.yaml":   "version: 2",
			},
			checkResult: func(t *testing.T, conf *config.Config) {
				require.NotNil(t, conf)
				assert.Equal(t, 1, conf.Version)
			},
		},
		{
			name:     "explicit config file with unsupported extension",
			settings: &cli.EnvSettings{ConfigFile: "my-goship.json"},
			files: map[string]string{
				"my-goship.json": `{}`,
			},
			checkError: func(t *testing.T, err error) {
				var unsupportedErr config.UnsupportedFileTypeError
				require.ErrorAs(t, err, &unsupportedErr)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fs := afero.NewMemMapFs()
			for name, content := range tt.files {
				t.Logf("prepare file %s", name)
				path, err := filepath.Abs(name)
				require.NoError(t, err)
				file, err := fs.Create(path)
				require.NoError(t, err)
				_, err = file.WriteString(content)
				require.NoError(t, err)
				err = file.Close()
				require.NoError(t, err)
			}

			conf, err := config.LoadConfiguration(fs, tt.settings)
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
			if tt.checkResult != nil {
				tt.checkResult(t, conf)
			}
		})
	}
}
