package config

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/spf13/afero"

	"github.com/skhome/goship/internal/cli"
)

const defaultBasename = ".goship"

type extension string

const (
	yamlExtension extension = ".yaml"
	ymlExtension  extension = ".yml"
	tomlExtension extension = ".toml"
)

var extensionPrecedence = []extension{
	yamlExtension, ymlExtension, tomlExtension,
}

type parserFunc func(data []byte, filename string) (*Config, error)

var extensionParsers = map[extension]parserFunc{
	yamlExtension: ParseYAML,
	ymlExtension:  ParseYAML,
	tomlExtension: ParseTOML,
}

// LoadConfiguration reads and parses the config file at path.
func LoadConfiguration(settings *cli.EnvSettings) (*Config, error) {
	fs := settings.Filesystem()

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
