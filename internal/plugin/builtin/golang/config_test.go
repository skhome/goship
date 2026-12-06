package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildResolveDefaults(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		build       Build
		checkResult func(t *testing.T, build Build)
	}{
		{
			name:  "empty build generates default targets",
			build: Build{},
			checkResult: func(t *testing.T, build Build) {
				assert.Equal(t, []Target{
					{Goos: "linux", Goarch: "amd64", Goamd64: "v1"},
					{Goos: "linux", Goarch: "arm64", Goarm64: "v8.0"},
					{Goos: "darwin", Goarch: "amd64", Goamd64: "v1"},
					{Goos: "darwin", Goarch: "arm64", Goarm64: "v8.0"},
					{Goos: "windows", Goarch: "amd64", Goamd64: "v1"},
					{Goos: "windows", Goarch: "arm64", Goarm64: "v8.0"},
				}, build.Targets)
			},
		},
		{
			name: "supported explicit targets pass through unchanged",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "amd64"},
				{Goos: "darwin", Goarch: "arm64", Goarm64: "v8.0"},
			}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 2)
				assert.Equal(t, []Target{
					{Goos: "linux", Goarch: "amd64"},
					{Goos: "darwin", Goarch: "arm64", Goarm64: "v8.0"},
				}, build.Targets)
			},
		},
		{
			name: "explicit nonsensical targets pass through ResolveDefaults untouched",
			build: Build{Targets: []Target{
				{Goos: "darwin", Goarch: "riscv64"},
				{Goos: "windows", Goarch: "ppc64"},
				{Goos: "darwin", Goarch: "386"},
			}},
			checkResult: func(t *testing.T, build Build) {
				// ResolveDefaults no longer filters explicit targets; Validate rejects them
				require.Len(t, build.Targets, 3)
			},
		},
		{
			name: "pair validity is os-scoped in the generated matrix",
			build: Build{
				Goos:   []Goos{"linux", "darwin"},
				Goarch: []Goarch{"riscv64"},
			},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "riscv64", Goriscv64: defaultGoriscv64}, build.Targets[0])
			},
		},
		{
			name: "386 in the generated matrix carries no variants",
			build: Build{
				Goos:   []Goos{"linux", "windows"},
				Goarch: []Goarch{"386"},
			},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 2)
				assert.Equal(t, []Target{
					{Goos: "linux", Goarch: "386"},
					{Goos: "windows", Goarch: "386"},
				}, build.Targets)
			},
		},
		{
			name: "generated matrix prunes targets whose variant belongs to a foreign arch",
			build: Build{
				Goos:   []Goos{"linux"},
				Goarch: []Goarch{"amd64"},
				Goarm:  []string{"7"},
			},
			checkResult: func(t *testing.T, build Build) {
				// the Goarch list only contains amd64, so the Goarm list is unused
				// and the matrix generates a single supported target
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64", Goamd64: "v1"}, build.Targets[0])
			},
		},
		{
			name: "generated matrix with unsupported variant values is filtered",
			build: Build{
				Goos:    []Goos{"linux"},
				Goarch:  []Goarch{"amd64"},
				Goamd64: []string{"v1", "v9"},
			},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64", Goamd64: "v1"}, build.Targets[0])
			},
		},
		{
			name:  "empty variant is allowed",
			build: Build{Targets: []Target{{Goos: "linux", Goarch: "riscv64"}}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "riscv64"}, build.Targets[0])
			},
		},
		{
			name: "supported variants survive",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "amd64", Goamd64: "v3"},
				{Goos: "linux", Goarch: "arm64", Goarm64: "v9.1"},
				{Goos: "linux", Goarch: "ppc64", Goppc64: "power9"},
				{Goos: "linux", Goarch: "riscv64", Goriscv64: "rva23u64"},
			}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 4)
				assert.Equal(t, []Target{
					{Goos: "linux", Goarch: "amd64", Goamd64: "v3"},
					{Goos: "linux", Goarch: "arm64", Goarm64: "v9.1"},
					{Goos: "linux", Goarch: "ppc64", Goppc64: "power9"},
					{Goos: "linux", Goarch: "riscv64", Goriscv64: "rva23u64"},
				}, build.Targets)
			},
		},
		{
			name: "generated matrix prunes unsupported os/arch pairs",
			build: Build{
				Goos:   []Goos{"linux", "plan9", "windows"},
				Goarch: []Goarch{"amd64", "mips", "ppc64"},
			},
			checkResult: func(t *testing.T, build Build) {
				// linux supports all three arches; windows only amd64; plan9 is unknown
				require.Len(t, build.Targets, 3)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64", Goamd64: "v1"}, build.Targets[0])
				assert.Equal(t, Target{Goos: "linux", Goarch: "ppc64", Goppc64: "power8"}, build.Targets[1])
				assert.Equal(t, Target{Goos: "windows", Goarch: "amd64", Goamd64: "v1"}, build.Targets[2])
			},
		},
		{
			name: "ignore without variant drops the whole generated pair",
			build: Build{
				Goos:   []Goos{"linux"},
				Goarch: []Goarch{"amd64", "arm64"},
				Ignore: []Target{{Goos: "linux", Goarch: "amd64"}},
			},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "arm64", Goarm64: "v8.0"}, build.Targets[0])
			},
		},
		{
			name: "ignore with variant drops only that variant",
			build: Build{
				Goos:    []Goos{"linux"},
				Goarch:  []Goarch{"amd64"},
				Goamd64: []string{"v1", "v2", "v3"},
				Ignore:  []Target{{Goos: "linux", Goarch: "amd64", Goamd64: "v2"}},
			},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 2)
				assert.Equal(t, []Target{
					{Goos: "linux", Goarch: "amd64", Goamd64: "v1"},
					{Goos: "linux", Goarch: "amd64", Goamd64: "v3"},
				}, build.Targets)
			},
		},
		{
			name: "explicit targets skip the ignore list",
			build: Build{
				Targets: []Target{{Goos: "linux", Goarch: "amd64"}},
				Ignore:  []Target{{Goos: "linux", Goarch: "amd64"}},
			},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64"}, build.Targets[0])
			},
		},
		{
			name:  "generated matrix filters unsupported entries",
			build: Build{Goos: []Goos{"linux", "plan9"}, Goarch: []Goarch{"amd64", "mips"}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64", Goamd64: "v1"}, build.Targets[0])
			},
		},
		{
			name:  "generated matrix with empty os and arch is filtered",
			build: Build{Goos: []Goos{""}, Goarch: []Goarch{""}},
			checkResult: func(t *testing.T, build Build) {
				assert.Empty(t, build.Targets)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			tt.build.ResolveDefaults("")
			tt.checkResult(t, tt.build)
		})
	}
}

func TestConfigValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		builds     []Build
		project    string
		checkError func(t *testing.T, err error)
	}{
		{
			name:    "empty config is valid",
			builds:  nil,
			project: "myapp",
		},
		{
			name:    "unique explicit ids are valid",
			builds:  []Build{{ID: "app"}, {ID: "sidecar"}},
			project: "myapp",
		},
		{
			name:    "a single empty id is valid after defaulting",
			builds:  []Build{{}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:    "two empty ids collide after defaulting to the project name",
			builds:  []Build{{}, {}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `builds[1]: duplicate build id "myapp", first seen at builds[0]`)
			},
		},
		{
			name:    "empty id collides with an explicit id equal to the project name",
			builds:  []Build{{ID: "myapp"}, {}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `builds[1]: duplicate build id "myapp", first seen at builds[0]`)
			},
		},
		{
			name:    "duplicate explicit ids are reported",
			builds:  []Build{{ID: "app"}, {ID: "sidecar"}, {ID: "app"}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `builds[2]: duplicate build id "app", first seen at builds[0]`)
			},
		},
		{
			name:    "unsupported goos in a build is reported",
			builds:  []Build{{Goos: []Goos{"plan9"}, Goarch: []Goarch{"amd64"}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `goos[0]: unsupported goos "plan9"`)
			},
		},
		{
			name:    "unsupported goarch in a build is reported",
			builds:  []Build{{Goos: []Goos{"linux"}, Goarch: []Goarch{"mips"}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `goarch[0]: unsupported goarch "mips"`)
			},
		},
		{
			name:    "unsupported variant value in a build is reported",
			builds:  []Build{{Goos: []Goos{"linux"}, Goarch: []Goarch{"amd64"}, Goamd64: []string{"v9"}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `goamd64[0]: unsupported variant value "v9"`)
			},
		},
		{
			name:    "unsupported explicit target pair is reported",
			builds:  []Build{{Targets: []Target{{Goos: "darwin", Goarch: "ppc64"}}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `targets[0]: goarch: unsupported goarch "ppc64" for goos "darwin"`)
			},
		},
		{
			name:    "duplicate explicit targets are reported",
			builds:  []Build{{Targets: []Target{{Goos: "linux", Goarch: "amd64"}, {Goos: "linux", Goarch: "amd64"}}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `targets[1]: duplicate target "linux-amd64", first seen at targets[0]`)
			},
		},
		{
			name:    "invalid env entry is reported",
			builds:  []Build{{Env: []string{"FOO=bar", "INVALID"}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `env[1]: invalid environment variable "INVALID", expected KEY=VALUE`)
			},
		},
		{
			name:    "unclean build dir is reported",
			builds:  []Build{{Dir: "./cmd//app"}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, "dir: invalid path")
			},
		},
		{
			name:    "multiple problems are joined into one error",
			builds:  []Build{{ID: "app", Goos: []Goos{"plan9"}, Env: []string{"BAD"}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `goos[0]: unsupported goos "plan9"`)
				require.ErrorContains(t, err, `env[0]: invalid environment variable "BAD"`)
			},
		},
		{
			name:    "ignore entries only need a well-formed shape",
			builds:  []Build{{Goos: []Goos{"linux"}, Goarch: []Goarch{"amd64"}, Ignore: []Target{{Goos: "linux", Goarch: "amd64"}}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:    "ignore entry with unsupported goos is reported",
			builds:  []Build{{Goos: []Goos{"linux"}, Goarch: []Goarch{"amd64"}, Ignore: []Target{{Goos: "plan9", Goarch: "amd64"}}}},
			project: "myapp",
			checkError: func(t *testing.T, err error) {
				require.Error(t, err)
				require.ErrorContains(t, err, `ignore[0]: goos: unsupported goos "plan9"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := &Config{Builds: tt.builds}
			cfg.ResolveDefaults(tt.project)

			err := cfg.Validate()
			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
