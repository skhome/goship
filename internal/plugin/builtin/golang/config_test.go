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
			name: "explicit targets filter unsupported os and arch",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "amd64"},
				{Goos: "plan9", Goarch: "amd64"},
				{Goos: "linux", Goarch: "mips"},
				{},
			}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64"}, build.Targets[0])
			},
		},
		{
			name: "nonsensical os+arch pairs are dropped",
			build: Build{Targets: []Target{
				{Goos: "darwin", Goarch: "riscv64"},
				{Goos: "windows", Goarch: "ppc64"},
				{Goos: "darwin", Goarch: "386"},
			}},
			checkResult: func(t *testing.T, build Build) {
				assert.Empty(t, build.Targets)
			},
		},
		{
			name: "pair validity is os-scoped",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "riscv64"},
				{Goos: "darwin", Goarch: "riscv64"},
			}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 1)
				assert.Equal(t, Target{Goos: "linux", Goarch: "riscv64"}, build.Targets[0])
			},
		},
		{
			name: "386 survives via its explicit case, variants are dropped",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "386"},
				{Goos: "linux", Goarch: "386", Goamd64: "v1"},
				{Goos: "windows", Goarch: "386"},
			}},
			checkResult: func(t *testing.T, build Build) {
				require.Len(t, build.Targets, 2)
				assert.Equal(t, []Target{
					{Goos: "linux", Goarch: "386"},
					{Goos: "windows", Goarch: "386"},
				}, build.Targets)
			},
		},
		{
			name: "variant with foreign arch is dropped",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "amd64", Goarm: "7"},
			}},
			checkResult: func(t *testing.T, build Build) {
				assert.Empty(t, build.Targets)
			},
		},
		{
			name:  "unsupported variant value is dropped",
			build: Build{Targets: []Target{{Goos: "linux", Goarch: "amd64", Goamd64: "v9"}}},
			checkResult: func(t *testing.T, build Build) {
				assert.Empty(t, build.Targets)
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
			name: "duplicates are removed, first occurrence kept",
			build: Build{Targets: []Target{
				{Goos: "linux", Goarch: "amd64"},
				{Goos: "linux", Goarch: "amd64"},
				{Goos: "darwin", Goarch: "arm64", Goarm64: "v8.0"},
				{Goos: "linux", Goarch: "amd64"},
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
