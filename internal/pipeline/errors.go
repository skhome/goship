package pipeline

import "fmt"

type UnknownPluginError string

func (e UnknownPluginError) Error() string {
	return fmt.Sprintf("plugin %s is unknown", string(e))
}
