package config

import (
	"fmt"
	"strings"
)

type UnsupportedVersionError int

func (e UnsupportedVersionError) Error() string {
	return fmt.Sprintf("Unsupported config version '%d', expected '%d'", e, supportedVersion)
}

type MissingConfigurationFileError string

func (e MissingConfigurationFileError) Error() string {
	return "Could not find configuration file " + string(e)
}

type UnsupportedFileTypeError string

func (e UnsupportedFileTypeError) Error() string {
	return fmt.Sprintf("configuration file extension '%s' is not supported", string(e))
}

// ValidationError describes a single invalid or missing configuration property.
type ValidationError struct {
	Field   []string
	Problem string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", strings.Join(e.Field, "."), e.Problem)
}
