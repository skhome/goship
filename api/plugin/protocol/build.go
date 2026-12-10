package protocol

// ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
// ┃                          BUILD                          ┃
// ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

// MethodBuild is the method name for the build request.
//
// The build request is sent from the host to the plugin to compile the source
// code in the workspace into binary artifacts.
const MethodBuild string = "build/build"

// BuildParams contains the parameters for the build request.
type BuildParams struct {
	// DistDir is the resolved, validated, absolute path to the distribution
	// directory where artifacts should be written.
	// The host guarantees at request time that it exists, is a directory and is writable.
	DistDir string `json:"distDir"`
	// Parallelism is the maximum number of parallel workers a plugin may use.
	// Zero means unspecified: plugins should fall back to their own default.
	Parallelism int `json:"parallelism,omitempty"`
	// Template is the data set made available to template strings in the
	// plugin configuration (see [TemplateModel]). The host fills it as
	// pipeline data becomes available and sends it to plugins with their params.
	Template TemplateModel `json:"template"`
}

// BuildResult contains the result of the build request.
type BuildResult struct {
	// Artifacts is the list of artifacts produced by the build.
	// It may be empty if the build produced nothing uploadable.
	Artifacts []Artifact `json:"artifacts,omitempty"`
}
