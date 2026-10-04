// Package config defines the on-disk configuration that drives gossip's
// plugin pipeline.
//
// A config file is a YAML document like:
//
//	version: 1
//	plugins:
//	  - name: go
//	  - name: gitlab
//	    path: ./gossip/plugins/gitlab
//
// Each entry in plugins names an external plugin program. path is
// optional: when absent, the plugin is located by name on $PATH.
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
	Version int      `yaml:"version" json:"version"`
	Plugins []Plugin `yaml:"plugins" json:"plugins"`
}

// Plugin contains the configuration for a single plugin.
type Plugin struct {
	// Name is the identifier of the plugin.
	Name string `yaml:"name" json:"name"`
	// Path is the program to run. When empty the plugin is treated as a builtin plugin.
	Path string `yaml:"path,omitempty" json:"path,omitempty"`
	// Config is the plugin-specific configuration.
	Config any `yaml:"config,omitempty" json:"config,omitempty"`
}

// Load reads and parses the config file at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse decodes a gossip config document.
func Parse(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	if cfg.Version != SupportedVersion {
		return nil, fmt.Errorf("unsupported config version %d (want %d)", cfg.Version, SupportedVersion)
	}
	for i, p := range cfg.Plugins {
		if p.Name == "" {
			return nil, fmt.Errorf("plugins[%d]: name is required", i)
		}
	}
	return &cfg, nil
}
