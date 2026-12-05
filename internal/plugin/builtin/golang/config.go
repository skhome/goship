package golang

import "slices"

const (
	defaultGoamd64   = "v1"
	defaultGoarm     = "7"
	defaultGoarm64   = "v8.0"
	defaultGoppc64   = "power8"
	defaultGoriscv64 = "rva20u64"
)

type Goos = string

const (
	osLinux   Goos = "linux"
	osDarwin  Goos = "darwin"
	osWindows Goos = "windows"
)

type Goarch = string

const (
	goarch386     Goarch = "386"
	goarchAmd64   Goarch = "amd64"
	goarchArm     Goarch = "arm"
	goarchArm64   Goarch = "arm64"
	goarchPpc64   Goarch = "ppc64"
	goarchRiscv64 Goarch = "riscv64"
)

// supportedGoarchByGoos maps each supported operating system to the CPU
// architectures the Go toolchain can build for.
var supportedGoarchByGoos = map[Goos][]Goarch{
	osLinux:   {goarch386, goarchAmd64, goarchArm, goarchArm64, goarchPpc64, goarchRiscv64},
	osDarwin:  {goarchAmd64, goarchArm64},
	osWindows: {goarch386, goarchAmd64, goarchArm, goarchArm64},
}

// supportedGoamd64List contains the valid GOAMD64 microarchitecture levels.
var supportedGoamd64List = []string{"v1", "v2", "v3", "v4"}

// supportedGoarmList contains the valid GOARM architecture levels.
var supportedGoarmList = []string{"5", "6", "7"}

// supportedGoarm64List contains the valid GOARM64 architecture versions.
var supportedGoarm64List = []string{
	"v8.0", "v8.1", "v8.2", "v8.3", "v8.4", "v8.5", "v8.6", "v8.7", "v8.8", "v8.9",
	"v9.0", "v9.1", "v9.2", "v9.3", "v9.4", "v9.5",
}

// supportedGoppc64List contains the valid GOPPC64 ISA levels.
var supportedGoppc64List = []string{"power8", "power9", "power10"}

// supportedGoriscv64List contains the valid GORISCV64 user-mode profiles.
var supportedGoriscv64List = []string{"rva20u64", "rva22u64", "rva23u64"}

// Config is the plugin-specific configuration the host passes via InitializeParams.Config.
type Config struct {
	// Builds are the build configurations for this plugin.
	Builds []Build `json:"builds,omitempty"`
}

// ResolveDefaults fills in defaults for unset properties in the plugin configuration.
// The project name is passed down to every build as the default binary name.
func (c *Config) ResolveDefaults(project string) {
	if len(c.Builds) == 0 {
		c.Builds = []Build{{}}
	}
	for i := range c.Builds {
		c.Builds[i].ResolveDefaults(project)
	}
}

// BuildDetails contains additional build details that are shared across all targets.
type BuildDetails struct {
	// Ldflags contain linker flags.
	Ldflags []string `json:"ldflags,omitempty"`
	// Gcflags contain compiler flags.
	Gcflags []string `json:"gcflags,omitempty"`
	// Tags contain build tags.
	Tags []string `json:"tags,omitempty"`
	// Flags contain additional flags for the compiler.
	Flags []string `json:"flags,omitempty"`
	// Env contain environment variables in `KEY=VALUE` form.
	Env []string `json:"env,omitempty"`
}

// ResolveDefaults fills in the build details defaults for unset properties.
func (b *BuildDetails) ResolveDefaults() {
	if len(b.Ldflags) == 0 {
		b.Ldflags = []string{"-s -w -X main.builtBy=goship"}
	}
}

// Target is a single build target for an OS and architecture combination.
type Target struct {
	// Goos is the operating system to build for, e.g. "linux", "darwin".
	Goos Goos `json:"goos"`
	// Goarch is the CPU architecture to build for, e.g. "amd64", "arm64".
	Goarch Goarch `json:"goarch"`
	// Goamd64 is the AMD64 CPU architecture to build for, e.g. "v1" to "v4" microarchitecture levels.
	Goamd64 string `json:"goamd64,omitempty"`
	// Goarm is the ARM CPU architecture to build for, e.g. "7" for ARMv7.
	Goarm string `json:"goarm,omitempty"`
	// Goarm64 is the ARM64 CPU architecture to build for, e.g. "v8.0" or "v8.2".
	Goarm64 string `json:"goarm64,omitempty"`
	// Goppc64 is the PPC64 CPU architecture to build for, e.g. "power8" or "power9".
	Goppc64 string `json:"goppc64,omitempty"`
	// Goriscv64 is the RISC-V CPU architecture to build for, e.g. "riscv64".
	Goriscv64 string `json:"goriscv64,omitempty"`
}

// Env returns the GOOS, GOARCH and architecture variant environment variables
// for the target in the form expected by `go build`.
func (t Target) Env() []string {
	env := []string{"GOOS=" + t.Goos, "GOARCH=" + t.Goarch}
	if t.Goamd64 != "" {
		env = append(env, "GOAMD64="+t.Goamd64)
	}
	if t.Goarm != "" {
		env = append(env, "GOARM="+t.Goarm)
	}
	if t.Goarm64 != "" {
		env = append(env, "GOARM64="+t.Goarm64)
	}
	if t.Goppc64 != "" {
		env = append(env, "GOPPC64="+t.Goppc64)
	}
	if t.Goriscv64 != "" {
		env = append(env, "GORISCV64="+t.Goriscv64)
	}
	return env
}

// String returns the target as a "goos-goarch[-variant]" string.
func (t Target) String() string {
	target := t.Goos + "-" + t.Goarch
	if variant := t.variant(); variant != "" {
		target += "-" + variant
	}
	return target
}

// variant concatenates the architecture variant fields of the target.
// A supported target carries at most one such field; concatenation makes any
// unintended combination of several fields visible instead of hiding it.
func (t Target) variant() string {
	return t.Goamd64 + t.Goarm + t.Goarm64 + t.Goppc64 + t.Goriscv64
}

// isSupported reports whether the target constitutes a buildable os/arch combination
// with a supported architecture variant.
func (t Target) isSupported() bool {
	arches, ok := supportedGoarchByGoos[t.Goos]
	if !ok {
		return false
	}
	if !slices.Contains(arches, t.Goarch) {
		return false
	}

	switch t.Goarch {
	case goarchAmd64:
		return t.hasOnlyOwnVariant(0, supportedGoamd64List)
	case goarchArm:
		return t.hasOnlyOwnVariant(1, supportedGoarmList)
	case goarchArm64:
		return t.hasOnlyOwnVariant(2, supportedGoarm64List)
	case goarchPpc64:
		return t.hasOnlyOwnVariant(3, supportedGoppc64List)
	case goarchRiscv64:
		return t.hasOnlyOwnVariant(4, supportedGoriscv64List)
	case goarch386:
		return t.hasNoVariants()
	default:
		return false
	}
}

// hasNoVariants reports whether the target carries no architecture variant.
func (t Target) hasNoVariants() bool {
	return t.variant() == ""
}

// hasOnlyOwnVariant reports whether the variant field at index idx is either empty
// or a member of list, and every variant field not owned by the target's
// architecture is empty. idx selects the variant field owned by the target's
// architecture.
func (t Target) hasOnlyOwnVariant(idx int, list []string) bool {
	fields := [...]string{t.Goamd64, t.Goarm, t.Goarm64, t.Goppc64, t.Goriscv64}
	if fields[idx] != "" && !slices.Contains(list, fields[idx]) {
		return false
	}
	for i, field := range fields {
		if i != idx && field != "" {
			return false
		}
	}
	return true
}

// Build describes a single build configuration.
type Build struct {
	// BuildDetails contains additional build details that are shared across all targets.
	BuildDetails

	// ID is the identifier of the build, used to group related artifacts.
	ID string `json:"id,omitempty"`
	// Dir is the working directory for the build, relative to the workspace.
	Dir string `json:"dir,omitempty"`
	// Main is the entry point package or file to build.
	Main string `json:"main,omitempty"`
	// Binary is the output binary name.
	Binary string `json:"binary,omitempty"`
	// Goos contain the operating systems to build for.
	Goos []Goos `json:"goos,omitempty"`
	// Goarch contain the CPU architectures to build for.
	Goarch []Goarch `json:"goarch,omitempty"`
	// Goamd64 contain the AMD64 CPU architectures to build for.
	Goamd64 []string `json:"goamd64,omitempty"`
	// Goarm contain the ARM CPU architectures to build for.
	Goarm []string `json:"goarm,omitempty"`
	// Goarm64 contain the ARM64 CPU architectures to build for.
	Goarm64 []string `json:"goarm64,omitempty"`
	// Goppc64 contain the PPC64 CPU architectures (PowerPC) to build for.
	Goppc64 []string `json:"goppc64,omitempty"`
	// Goriscv64 contain the RISC-V CPU architectures to build for.
	Goriscv64 []string `json:"goriscv64,omitempty"`
	// Targets are the OS and architecture combinations to build for.
	// If set, it takes precedence over the Goos and Goarch lists as well as the ignores list.
	Targets []Target `json:"targets,omitempty"`
	// Ignore are the OS and architecture combinations to skip building for.
	Ignore []Target `json:"ignore,omitempty"`
	// Tool is the compiler tool to use for the build, e.g. "go", "gccgo", "tinygo".
	// Defaults to "go" if unset.
	Tool string `json:"tool,omitempty"`
	// Command is the command to run for the build.
	// Defaults to "build"".
	Command string `json:"command,omitempty"`
}

// ResolveDefaults fills in the build defaults for unset properties.
// The project name is used as the default binary name.
// If the user has defined targets, the Goos/Goarch matrix and Ignored lists are ignored.
func (b *Build) ResolveDefaults(project string) {
	if b.Tool == "" {
		b.Tool = "go"
	}
	if b.Command == "" {
		b.Command = "build"
	}
	if b.Dir == "" {
		b.Dir = "."
	}
	if b.Binary == "" {
		b.Binary = project
	}

	if len(b.Targets) == 0 {
		if len(b.Goos) == 0 {
			b.Goos = []Goos{osLinux, osDarwin, osWindows}
		}
		if len(b.Goarch) == 0 {
			b.Goarch = []Goarch{goarchAmd64, goarchArm64}
		}
		if len(b.Goamd64) == 0 {
			b.Goamd64 = []string{defaultGoamd64}
		}
		if len(b.Goarm) == 0 {
			b.Goarm = []string{defaultGoarm}
		}
		if len(b.Goarm64) == 0 {
			b.Goarm64 = []string{defaultGoarm64}
		}
		if len(b.Goppc64) == 0 {
			b.Goppc64 = []string{defaultGoppc64}
		}
		if len(b.Goriscv64) == 0 {
			b.Goriscv64 = []string{defaultGoriscv64}
		}
		b.generateBuildTargets()
	}

	b.filterTargets()

	(&b.BuildDetails).ResolveDefaults()
}

// filterTargets filters out unsupported and duplicate targets from the build's target list.
func (b *Build) filterTargets() {
	if len(b.Targets) == 0 {
		return
	}
	seen := make(map[string]bool, len(b.Targets))
	targets := make([]Target, 0, len(b.Targets))
	for i := range b.Targets {
		target := &b.Targets[i]
		if !target.isSupported() {
			continue
		}
		key := target.String()
		if seen[key] {
			continue
		}
		seen[key] = true
		targets = append(targets, *target)
	}
	b.Targets = targets
}

// generateBuildTargets builds the target matrix from the Goos and Goarch lists,
// honoring the Ignore list.
func (b *Build) generateBuildTargets() {
	var targets []Target

	// prepare the ignore lookup for quick lookup: fully ignored os-arch
	// pairs are tracked separately so that an ignore entry without variant
	// fields ignores all generated targets of that pair
	ignoredOsArch := make(map[string]bool)
	ignoredOsArchVariants := make(map[string]map[string]bool)
	for i := range b.Ignore {
		ignore := &b.Ignore[i]
		key := ignore.Goos + "-" + ignore.Goarch
		if ignore.variant() == "" {
			ignoredOsArch[key] = true
			continue
		}
		variants, ok := ignoredOsArchVariants[key]
		if !ok {
			variants = make(map[string]bool)
			ignoredOsArchVariants[key] = variants
		}
		variants[ignore.variant()] = true
	}

	// helper function to append a target if it's not ignored
	appendTarget := func(target Target) {
		key := target.Goos + "-" + target.Goarch
		if ignoredOsArch[key] {
			return
		}
		if variants, ok := ignoredOsArchVariants[key]; ok && variants[target.variant()] {
			return
		}
		targets = append(targets, target)
	}

	// generate matrix of targets based on Goos and Goarch combinations
	for _, os := range b.Goos {
		for _, arch := range b.Goarch {
			switch arch {
			case goarchAmd64:
				for _, goamd64 := range b.Goamd64 {
					appendTarget(Target{Goos: os, Goarch: arch, Goamd64: goamd64})
				}
			case goarchArm:
				for _, goarm := range b.Goarm {
					appendTarget(Target{Goos: os, Goarch: arch, Goarm: goarm})
				}
			case goarchArm64:
				for _, goarm64 := range b.Goarm64 {
					appendTarget(Target{Goos: os, Goarch: arch, Goarm64: goarm64})
				}
			case goarchPpc64:
				for _, goppc64 := range b.Goppc64 {
					appendTarget(Target{Goos: os, Goarch: arch, Goppc64: goppc64})
				}
			case goarchRiscv64:
				for _, goriscv64 := range b.Goriscv64 {
					appendTarget(Target{Goos: os, Goarch: arch, Goriscv64: goriscv64})
				}
			default:
				appendTarget(Target{Goos: os, Goarch: arch})
			}
		}
	}

	b.Targets = targets
}
