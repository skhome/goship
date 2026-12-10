package protocol

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                         VERSION                         ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

// MethodVersion is the method name for the version request.
//
// The version request is sent from the host to the plugin to collect version information
// from the workspace.
const MethodVersion string = "prepare/version"

// VersionProvider is a plugin capability that describes what kind of version information the plugin can usually
// collect from the workspace. This can influence decisions by the host in case multiple plugins are registered
// that provide version information.
type VersionProvider struct {
	// ProvidesVersionControlData indicates that the plugin can additionally collect version control data
	// (branch, tag, commit) from the workspace.
	ProvidesVersionControlData bool `json:"includeVersionControlData,omitempty"`
}

// VersionParams contains the parameters for the version request.
type VersionParams struct{}

// VersionResult contains the version information collected by the plugin from the workspace.
type VersionResult struct {
	// VersionData holds the version information collected from the workspace.
	VersionData
}
