package config

import "fmt"

type UnsupportedVersionError int

func (e UnsupportedVersionError) Error() string {
	return fmt.Sprintf("Unsupported config version '%d', expected '%d'", e, SupportedVersion)
}
