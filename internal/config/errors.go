package config

import "fmt"

type UnsupportedVersionError int

func (e UnsupportedVersionError) Error() string {
	return fmt.Sprintf("Unsupported config version '%d', expected '%d'", e, supportedVersion)
}

type MissingConfigurationFile string

func (e MissingConfigurationFile) Error() string {
	return fmt.Sprintf("Could not find configuration file %s", string(e))
}

type UnsupportedFileTypeError string

func (e UnsupportedFileTypeError) Error() string {
	return fmt.Sprintf("configuration file extension '%s' is not supported", string(e))
}
