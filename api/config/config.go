package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// SupportedVersion is the config file version this release understands.
const SupportedVersion = 1

// Config is the decoded contents of a gossip config file.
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
	// Config is the plugin-specific configuration.
	Config any `json:"config,omitempty" yaml:"config,omitempty"`
}

// Load reads and parses the config file at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseYAML(data)
}

// ParseYAML decodes a gossip config document.
func ParseYAML(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse configuration file: %w", err)
	}
	if cfg.Version != SupportedVersion {
		return nil, UnsupportedVersionError(cfg.Version)
	}
	return &cfg, nil
}
