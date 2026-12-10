package protocol

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                          BASIC                          ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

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

// VersionData describes the version data set available for a pipeline run.
// It is the shared payload embedded by [VersionResult]; the host consolidates
// it into a [TemplateModel] that is carried on [BuildParams].
type VersionData struct {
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

// TemplateModel is the data set made available to template strings in
// the configuration. The host fills it as pipeline data becomes available
// and sends it to plugins as the template data set of the build request.
type TemplateModel struct {
	// ProjectName is the name of the project being built.
	ProjectName string `json:"projectName"`
	// Version is the current version of the project, if one could be detected.
	Version string `json:"version,omitempty"`
	// Branch is the current branch, if HEAD points to a branch.
	Branch string `json:"branch,omitempty"`
	// Tag is the current tag, if HEAD points to a tag.
	Tag string `json:"tag,omitempty"`
	// PreviousTag is the previously built version, if known.
	PreviousTag string `json:"previousTag,omitempty"`
	// ShortCommit is the abbreviated revision identifier of the build.
	ShortCommit string `json:"shortCommit,omitempty"`
	// FullCommit is the full revision identifier of the build.
	FullCommit string `json:"fullCommit,omitempty"`
	// Committer is the actor who created the commit.
	Committer Identity `json:"committer"`
	// Author is the actor who authored the commit.
	Author Identity `json:"author"`
	// Tagger is the actor who tagged the commit.
	Tagger Identity `json:"tagger"`
	// WorktreeState is either 'dirty' or 'clean'.
	WorktreeState string `json:"worktreeState,omitempty"`
	// IsWorktreeDirty indicates whether the working tree has uncommitted changes.
	IsWorktreeDirty bool `json:"isWorktreeDirty,omitempty"`
	// IsWorktreeClean indicates whether the working tree is clean.
	IsWorktreeClean bool `json:"isWorktreeClean,omitempty"`
	// Major is only filled if the version follows semver syntax.
	Major int `json:"major,omitempty"`
	// Minor is only filled if the version follows semver syntax.
	Minor int `json:"minor,omitempty"`
	// Patch is only filled if the version follows semver syntax.
	Patch int `json:"patch,omitempty"`
	// Prerelease is only filled if the version follows semver syntax.
	Prerelease string `json:"prerelease,omitempty"`
	// RawVersion is {.Major}.{.Minor}.{.Patch} of a semver version.
	RawVersion string `json:"rawVersion,omitempty"`
	// IsRelease is true if this is a regular release.
	IsRelease bool `json:"isRelease,omitempty"`
	// IsSnapshot is true if --snapshot is set, otherwise false.
	IsSnapshot bool `json:"isSnapshot,omitempty"`
	// Now is the current time in RFC3339 format.
	Now string `json:"now,omitempty"`
	// Dist is the absolute path to the dist directory.
	Dist string `json:"dist,omitempty"`
}
