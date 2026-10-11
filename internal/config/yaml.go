package config

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// UnmarshalYAML implements [yaml.Unmarshaler].
func (p *Plugin) UnmarshalYAML(node *yaml.Node) error {
	// first pass: capture all properties into a map
	var raw map[string]any
	if err := node.Decode(&raw); err != nil {
		return err
	}

	// second pass: decode known fields into struct
	// We use a type alias to avoid endless decode loop
	type plain Plugin
	if err := node.Decode((*plain)(p)); err != nil {
		return err
	}

	// collect extra properties
	p.Extra = make(map[string]any)
	known := map[string]bool{"name": true, "path": true}
	for k, v := range raw {
		if !known[k] {
			p.Extra[k] = v
		}
	}

	return nil
}

// ParseYAML decodes a goship config document.
func ParseYAML(data []byte, filename string) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse configuration file %s: %w", filename, err)
	}
	if cfg.Version != 0 && cfg.Version != supportedVersion {
		return nil, UnsupportedVersionError(cfg.Version)
	}
	return &cfg, nil
}
