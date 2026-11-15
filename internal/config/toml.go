package config

import (
	"bytes"
	"fmt"

	"github.com/pelletier/go-toml/v2"
)

// UnmarshalTOML implements [unstable.Unmarshaler].
func (p *PluginConfig) UnmarshalTOML(data []byte) error {
	// first pass: capture all properties into a map
	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		return err
	}

	// second pass: decode known fields into struct
	// We use a type alias to avoid endless decode loop
	type plain PluginConfig
	if err := toml.Unmarshal(data, (*plain)(p)); err != nil {
		return err
	}

	p.collectExtra(raw)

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
