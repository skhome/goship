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

// ArtifactType categorizes a build artifact independent of the toolchain
// that produced it.
type ArtifactType string

// Standard artifact types plugins are recommended to use.
// Plugins may use any type string, but using these lets hosts reason about
// artifacts generically (e.g. checksumming binaries, archiving binaries).
const (
	// ArtifactTypeBinary is a compiled executable or shared library.
	ArtifactTypeBinary ArtifactType = "binary"
	// ArtifactTypeArchive is a compressed archive of build outputs (e.g. tar.gz, zip).
	ArtifactTypeArchive ArtifactType = "archive"
	// ArtifactTypePackage is a platform-specific package (e.g. deb, rpm, appimage).
	ArtifactTypePackage ArtifactType = "package"
	// ArtifactTypeChecksum is a digest/checksum file covering other artifacts.
	ArtifactTypeChecksum ArtifactType = "checksum"
	// ArtifactTypeSignature is a cryptographic signature or attestation for other artifacts.
	ArtifactTypeSignature ArtifactType = "signature"
	// ArtifactTypeSbom is a Software Bill of Materials (e.g. CycloneDX, SPDX).
	ArtifactTypeSbom ArtifactType = "sbom"
	// ArtifactTypeMetadata is descriptive/machine metadata (e.g. manifest, JSON descriptor).
	ArtifactTypeMetadata ArtifactType = "metadata"
)

// Artifact describes a single artifact produced by a build,
// independent of the language or toolchain (Go, C, Rust, Zig, …) that created it.
type Artifact struct {
	// Name is the human/machine-oriented name of the artifact, e.g. "app_linux_amd64.tar.gz".
	Name string `json:"name"`
	// Path is the absolute filesystem path where the artifact was written.
	Path string `json:"path"`
	// OS is the operating system the artifact targets, e.g. "linux", "darwin".
	// Empty when the artifact is platform-independent.
	OS string `json:"os,omitempty"`
	// Arch is the CPU architecture the artifact was built for, e.g. "amd64", "arm64".
	// Empty when the artifact is platform-independent.
	Arch string `json:"arch,omitempty"`
	// Target is the fully-qualified build target in the *toolchain's own* vocabulary,
	// e.g. "linux/amd64" (go build), "x86_64-unknown-linux-gnu" (Rust/C triplets),
	// or a Zig triple. Empty when the artifact is platform-independent.
	// Note: OS/Arch are the normalized cross-toolchain coordinates; Target is the verbatim
	// toolchain spelling — hosts should match on OS/Arch and display/record Target.
	Target string `json:"target,omitempty"`
	// Type categorizes the artifact. One of the standard ArtifactType constants is recommended.
	Type ArtifactType `json:"type"`
	// Extras carries additional, plugin-specific metadata about the artifact.
	// Values must be JSON-serializable. Common conventions (inspired by goreleaser's
	// Extra* keys): "id" for grouping related artifacts, "digest" or "checksum"
	// as "<algorithm>:<hex>" (e.g. "sha256:…"), "size" as bytes, "format" for the
	// archive/package format, "compiler" or "builder" identifying what produced it.
	Extras map[string]any `json:"extras,omitempty"`
}

// BuildResult contains the result of the build request.
type BuildResult struct {
	// Artifacts is the list of artifacts produced by the build.
	// It may be empty if the build produced nothing uploadable.
	Artifacts []Artifact `json:"artifacts,omitempty"`
}
