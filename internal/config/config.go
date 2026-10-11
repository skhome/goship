package config

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/skhome/goship/internal/cli"
	"github.com/spf13/afero"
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
	Version int      `json:"version" yaml:"version"`
	Plugins []Plugin `json:"plugins" yaml:"plugins"`
}

// Plugin contains the configuration for a single plugin.
type Plugin struct {
	// Name is the identifier of the plugin.
	Name string `json:"name" yaml:"name"`
	// Path is the program to run. When empty the plugin is treated as a builtin plugin.
	Path string `json:"path,omitempty" yaml:"path,omitempty"`
	// Extra collects the plugin-specific configuration properties.
	Extra map[string]any `json:"-" yaml:"-"`
}

// Load reads and parses the config file at path.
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
		return path, MissingConfigurationFile(path)
	}
	fpath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("failed to determine absolute path for %s: %w", path, err)
	}
	if _, err := fs.Stat(fpath); err != nil {
		return "", MissingConfigurationFile(path)
	}
	return fpath, nil
}
