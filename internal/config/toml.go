package config

import (
	"bytes"
	"fmt"

	"github.com/pelletier/go-toml/v2"
)

// UnmarshalTOML implements [unstable.Unmarshaler].
func (p *Plugin) UnmarshalTOML(data []byte) error {
	// first pass: capture all properties into a map
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return err
	}

	// second pass: decode known fields into struct
	// We use a type alias to avoid endless decode loop
	type plain Plugin
	if err := toml.Unmarshal(data, (*plain)(p)); err != nil {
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

func ParseTOML(data []byte, filename string) (*Config, error) {
	var cfg Config
	decoder := toml.NewDecoder(bytes.NewBuffer(data)).EnableUnmarshalerInterface()
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("failed to parse configuration file %s: %w", filename, err)
	}
	if cfg.Version != 0 && cfg.Version != supportedVersion {
		return nil, UnsupportedVersionError(cfg.Version)
	}
	return &cfg, nil
}
