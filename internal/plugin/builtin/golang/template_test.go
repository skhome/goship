package golang

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
)

func TestConfig_RenderTemplates(t *testing.T) {
	t.Parallel()

	fullModel := protocol.TemplateModel{
		ProjectName:     "goship",
		Version:         "v1.2.3",
		PreviousTag:     "v1.2.2",
		Branch:          "main",
		Tag:             "v1.2.3",
		FullCommit:      "a563c5b78d9e0f1a2b3c4d5e6f708192a3b4c5d6",
		ShortCommit:     "a563c5b",
		Committer:       protocol.Identity{Name: "Committer", Email: "committer@example.com", When: "2026-12-08T19:00:00Z"},
		WorktreeState:   "dirty",
		IsWorktreeDirty: true,
		Major:           1,
		Minor:           2,
		Patch:           3,
		Prerelease:      "",
		RawVersion:      "1.2.3",
		IsRelease:       true,
		IsSnapshot:      false,
		Now:             "2026-12-08T19:00:00Z",
		Dist:            "/home/sascha/projects/github/goship/dist",
	}

	tests := []struct {
		name        string
		build       Build
		model       protocol.TemplateModel
		checkResult func(t *testing.T, err error, build Build)
	}{
		{
			name: "renders all templatable fields",
			build: Build{BuildDetails: BuildDetails{
				Ldflags: []string{"-X main.version={{ .Version }}"},
				Gcflags: []string{"-trimpath={{ .Branch }}"},
				Flags:   []string{"-race={{ .IsWorktreeDirty }}"},
				Tags:    []string{"tag-{{ .Tag }}"},
				Env:     []string{"BUILD_DATE={{ .ShortCommit }}"},
			}},
			model: fullModel,
			checkResult: func(t *testing.T, err error, build Build) {
				require.NoError(t, err)
				assert.Equal(t, "-X main.version=v1.2.3", build.Ldflags[0])
				assert.Equal(t, "-trimpath=main", build.Gcflags[0])
				assert.Equal(t, "-race=true", build.Flags[0])
				assert.Equal(t, "tag-v1.2.3", build.Tags[0])
				assert.Equal(t, "BUILD_DATE=a563c5b", build.Env[0])
			},
		},
		{
			name: "renders the semver decomposition",
			build: Build{BuildDetails: BuildDetails{
				Ldflags: []string{"-X main.semver={{ .Major }}.{{ .Minor }}.{{ .Patch }} -X main.raw={{ .RawVersion }} -X main.pre={{ .Prerelease }}"},
			}},
			model: fullModel,
			checkResult: func(t *testing.T, err error, build Build) {
				require.NoError(t, err)
				assert.Equal(t, "-X main.semver=1.2.3 -X main.raw=1.2.3 -X main.pre=", build.Ldflags[0])
			},
		},
		{
			name: "renders project and dist values",
			build: Build{BuildDetails: BuildDetails{
				Env: []string{"PROJECT={{ .ProjectName }}", "DIST={{ .Dist }}"},
			}},
			model: fullModel,
			checkResult: func(t *testing.T, err error, build Build) {
				require.NoError(t, err)
				assert.Equal(t, "PROJECT=goship", build.Env[0])
				assert.Equal(t, "DIST=/home/sascha/projects/github/goship/dist", build.Env[1])
			},
		},
		{
			name: "non-templated values stay byte-identical",
			build: Build{BuildDetails: BuildDetails{
				Ldflags: []string{"-X main.version=static", `-w -s "extra spaces"`},
				Env:     []string{"PLAIN=value with braces { and }} but no template"},
				Tags:    []string{"plain"},
			}},
			model: fullModel,
			checkResult: func(t *testing.T, err error, build Build) {
				require.NoError(t, err)
				assert.Equal(t, []string{"-X main.version=static", `-w -s "extra spaces"`}, build.Ldflags)
				assert.Equal(t, "PLAIN=value with braces { and }} but no template", build.Env[0])
				assert.Equal(t, []string{"plain"}, build.Tags)
			},
		},
		{
			name: "invalid template syntax reports the field",
			build: Build{BuildDetails: BuildDetails{
				Ldflags: []string{"-X main.version={{ .Version }}, broken {{ .FullCommit"},
			}},
			model: fullModel,
			checkResult: func(t *testing.T, err error, build Build) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "ldflags[0]")
				assert.Equal(t, []string{"-X main.version={{ .Version }}, broken {{ .FullCommit"}, build.Ldflags)
			},
		},
		{
			name: "missing data produces an error",
			build: Build{BuildDetails: BuildDetails{
				Tags: []string{"tag-{{ .Nope }}"},
			}},
			model: fullModel,
			checkResult: func(t *testing.T, err error, _ Build) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "tags[0]")
			},
		},
		{
			name: "zero-value model renders missing keys as empty",
			build: Build{BuildDetails: BuildDetails{
				Env: []string{"VERSION={{ .Version }}"},
			}},
			model: protocol.TemplateModel{},
			checkResult: func(t *testing.T, err error, build Build) {
				require.NoError(t, err)
				assert.Equal(t, "VERSION=", build.Env[0])
			},
		},
		{
			name: "worktree state affects output",
			build: Build{BuildDetails: BuildDetails{
				Env: []string{"DIRTY={{ .IsWorktreeDirty }}", "STATE={{ .WorktreeState }}"},
			}},
			model: protocol.TemplateModel{WorktreeState: "clean", IsWorktreeClean: true},
			checkResult: func(t *testing.T, err error, build Build) {
				require.NoError(t, err)
				assert.Equal(t, "DIRTY=false", build.Env[0])
				assert.Equal(t, "STATE=clean", build.Env[1])
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := &Config{Builds: []Build{tt.build}}
			tt.checkResult(t, cfg.RenderTemplates(tt.model), cfg.Builds[0])
		})
	}
}
