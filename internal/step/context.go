package step

// PipelineContext carries data produced by pipeline steps for consumption by later steps.
type PipelineContext struct {
	// Version is the consolidated version data set by the DetectVersionStep.
	Version *Version
	// DistDir is the resolved, validated, absolute path to the distribution directory,
	// set by the DistCheckStep once it has confirmed the directory exists and is usable.
	DistDir string
	// Parallelism is the maximum number of parallel workers to use (e.g. for building artifacts).
	Parallelism int
}

// NewPipelineContext creates an empty pipeline context.
func NewPipelineContext() *PipelineContext {
	return &PipelineContext{}
}

// Identity describes the actor behind a commit or tag (a person, a bot, or a tool),
// with its name, contact email, and when it did the work.
type Identity struct {
	// Name is the full name.
	Name string `json:"name"`
	// Email is the contact email address.
	Email string `json:"email,omitempty"`
	// When is when the person did the work, in RFC3339 format.
	When string `json:"when,omitempty"`
}

// Version contains version information for this pipeline run.
type Version struct {
	// CurrentVersion is the current version we are building.
	// Should follow semver syntax.
	CurrentVersion string `json:"currentVersion"`
	// PreviousVersion is the previously built version.
	// Should follow semver syntax.
	PreviousVersion string `json:"previousVersion,omitempty"`
	// Branch is the current branch, if a branch is active (HEAD points to a branch).
	Branch string `json:"branch,omitempty"`
	// Tag is the current tag, if a tag is active (HEAD points to a tag).
	Tag string `json:"tag,omitempty"`
	// Commit is the full revision identifier of the build (commit hash, changeset, or similar).
	Commit string `json:"commit,omitempty"`
	// Committer is the actor who created the commit.
	Committer *Identity `json:"committer,omitempty"`
	// Author is the actor who authored the commit.
	Author *Identity `json:"author,omitempty"`
	// Tagger is the actor who tagged the commit.
	Tagger *Identity `json:"tagger,omitempty"`
	// Dirty indicates whether the working tree has uncommitted changes.
	Dirty bool `json:"dirty,omitempty"`
}
