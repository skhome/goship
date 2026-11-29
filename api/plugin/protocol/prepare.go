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

// Identity describes the actor behind a commit (a person, a bot, or a
// tool), with its name, contact email, and when it did the work.
type Identity struct {
	// Name is the full name.
	Name string `json:"name"`
	// Email is the contact email address.
	// +Optional
	Email string `json:"email,omitempty"`
	// When is when the person did the work, in RFC3339 format.
	// +Optional
	When string `json:"when,omitempty"`
}

// VersionResult contains the version information collected by the plugin from the workspace.
type VersionResult struct {
	// CurrentVersion is the current version we are building.
	// Should follow semver syntax.
	CurrentVersion string `json:"currentVersion"`
	// PreviousVersion is the previously built version.
	// Should follow semver syntax.
	// +Optional
	PreviousVersion string `json:"previousVersion,omitempty"`
	// Branch is the current branch, if a branch is active (HEAD points to a branch).
	// +Optional
	Branch string `json:"branch,omitempty"`
	// Tag is the current tag, if a tag is active (HEAD points to a tag).
	// +Optional
	Tag string `json:"tag,omitempty"`
	// Commit is the full revision identifier of the build (commit hash, changeset, or similar).
	// +Optional
	Commit string `json:"commit,omitempty"`
	// Committer is the actor who created the commit.
	// +Optional
	Committer *Identity `json:"committer,omitempty"`
	// Author is the actor who authored the commit.
	// +Optional
	Author *Identity `json:"author,omitempty"`
	// Tagger is the actor who tagged the commit.
	// +Optional
	Tagger *Identity `json:"tagger,omitempty"`
	// Dirty indicates whether the working tree has uncommitted changes.
	// +Optional
	Dirty bool `json:"dirty,omitempty"`
}
