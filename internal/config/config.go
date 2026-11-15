package config

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/spf13/afero"

	"github.com/skhome/goship/internal/cli"
)

const (
	supportedVersion = 1

	defaultBasename = ".goship"

	yamlExtension extension = ".yaml"
	ymlExtension  extension = ".yml"
	tomlExtension extension = ".toml"
)

type extension string

var extensionPrecedence = []extension{
	yamlExtension, ymlExtension, tomlExtension,
}

var extensionParsers = map[extension]parserFunc{
	yamlExtension: ParseYAML,
	ymlExtension:  ParseYAML,
	tomlExtension: ParseTOML,
}

type parserFunc func(data []byte, filename string) (*Config, error)

// Config is the decoded contents of a goship config file.
type Config struct {
	Version int            `toml:"version" yaml:"version"`
	DistDir string         `toml:"dist"    yaml:"dist"`
	Plugins []PluginConfig `toml:"plugins" yaml:"plugins"`
}

// PluginConfig contains the configuration for a single plugin.
type PluginConfig struct {
	// Name is the identifier of the plugin.
	Name string `toml:"name" yaml:"name"`
	// External is an optional configuration for external plugins.
	External *ExternalPluginConfig `toml:"external,omitempty" yaml:"external,omitempty"`
	// Extra collects the plugin-specific configuration properties.
	Extra map[string]any `toml:"-" yaml:"-"`
}

// ExternalPluginConfig defines how to locate and start external plugins.
type ExternalPluginConfig struct {
	// Command is the path to the external executable.
	Command string `toml:"command" yaml:"command"`
	// Env contain additional environment properties for the plugin.
	Env map[string]string `toml:"env,omitempty" yaml:"env,omitempty"`
	// Args contain command line arguments to pass to the command.
	Args []string `toml:"args,omitempty" yaml:"args,omitempty"`
}

// LoadConfiguration reads and parses the config file at path.
func LoadConfiguration(fs afero.Fs, settings *cli.EnvSettings) (*Config, error) {
	fpath, err := resolveConfigFilePath(fs, settings.ConfigFile)
	if err != nil {
		return nil, err
	}

	content, err := afero.ReadFile(fs, fpath)
	if err != nil {
		return nil, err
	}

	ext := extension(filepath.Ext(fpath))
	if !slices.Contains(extensionPrecedence, ext) {
		return nil, UnsupportedFileTypeError(ext)
	}

	parse := extensionParsers[ext]
	return parse(content, fpath)
}

func resolveConfigFilePath(fs afero.Fs, path string) (string, error) {
	if path == "" {
		for _, ext := range extensionPrecedence {
			fname := string(defaultBasename + ext)
			fpath, err := filepath.Abs(fname)
			if err != nil {
				return "", fmt.Errorf("failed to determine absolute path for %s: %w", fname, err)
			}
			if _, err := fs.Stat(fpath); err == nil {
				return fpath, nil
			}
		}
		return path, MissingConfigurationFileError(path)
	}
	fpath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to determine absolute path for %s: %w", path, err)
	}
	if _, err := fs.Stat(fpath); err != nil {
		return "", MissingConfigurationFileError(path)
	}
	return fpath, nil
}
