package config

import "fmt"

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
