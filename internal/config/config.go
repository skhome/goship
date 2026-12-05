package config

import (
	"errors"
	"path/filepath"
	"slices"
	"strconv"
)

const (
	supportedVersion = 1
	defaultDistDir   = "dist"
)

// Config is the decoded contents of a goship config file.
type Config struct {
	Version int            `toml:"version" yaml:"version"`
	Project string         `toml:"project" yaml:"project"`
	DistDir string         `toml:"dist"    yaml:"dist"`
	Plugins []PluginConfig `toml:"plugins" yaml:"plugins"`
}

// ResolveDefaults fills in defaults for unset properties in the configuration.
// The workspace is used to derive the project name when none is configured.
func (c *Config) ResolveDefaults(workspace string) {
	if c.Version == 0 {
		c.Version = supportedVersion
	}
	if c.Project == "" {
		c.Project = filepath.Base(workspace)
	}
	if c.DistDir == "" {
		c.DistDir = defaultDistDir
	}
	c.DistDir = cleanPath(c.DistDir)
	for i := range c.Plugins {
		c.Plugins[i].ResolveDefaults()
	}
}

// Validate reports every invalid property as a single joined error.
// The optional prefixes extend the field paths used in the error messages.
func (c *Config) Validate(prefixes ...string) error {
	var errs error
	if c.Version != 0 && c.Version != supportedVersion {
		errs = errors.Join(errs, UnsupportedVersionError(c.Version))
	}
	if err := validatePath(prefixes, "dist", c.DistDir); err != nil {
		errs = errors.Join(errs, err)
	}
	for i := range c.Plugins {
		prefix := append(slices.Clone(prefixes), "plugins["+strconv.Itoa(i)+"]")
		errs = errors.Join(errs, c.Plugins[i].Validate(prefix...))
	}
	return errs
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

// ResolveDefaults fills in the defaults of the optional external plugin configuration.
func (p *PluginConfig) ResolveDefaults() {
	if p.External != nil {
		p.External.ResolveDefaults()
	}
}

// Validate reports every invalid property of the plugin as a single joined error.
func (p *PluginConfig) Validate(prefixes ...string) error {
	var errs error
	if p.Name == "" {
		field := append(slices.Clone(prefixes), "name")
		errs = errors.Join(errs, ValidationError{Field: field, Problem: "required"})
	}
	if p.External != nil {
		prefix := append(slices.Clone(prefixes), "external")
		errs = errors.Join(errs, p.External.Validate(prefix...))
	}
	return errs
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

// ResolveDefaults cleans the external command path.
func (e *ExternalPluginConfig) ResolveDefaults() {
	e.Command = cleanPath(e.Command)
}

// Validate reports an error if the external command is missing or not a clean path.
func (e *ExternalPluginConfig) Validate(prefixes ...string) error {
	return validatePath(prefixes, "command", e.Command)
}

// cleanPath normalizes the path; an empty value is returned as is.
func cleanPath(value string) string {
	if value == "" {
		return value
	}
	return filepath.Clean(value)
}

// validatePath checks a required path property and reports it under the given field.
func validatePath(prefixes []string, field, value string) error {
	path := append(slices.Clone(prefixes), field)
	if value == "" {
		return ValidationError{Field: path, Problem: "required"}
	}
	if filepath.Clean(value) != value {
		return ValidationError{Field: path, Problem: "invalid path"}
	}
	return nil
}
