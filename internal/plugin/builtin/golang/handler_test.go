package golang

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/spf13/afero"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
)

func TestInitialize(t *testing.T) {
	t.Parallel()

	defaultWorkspace := "/path/to/workspace"

	tests := []struct {
		name        string
		setup       func(t *testing.T, fs afero.Fs)
		params      *protocol.InitializeParams
		checkError  func(t *testing.T, err error)
		checkResult func(t *testing.T, res *protocol.InitializeResult, plugin *Plugin)
	}{
		{
			name: "basic initialize",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err, "Initialize should not return an error")
			},
			checkResult: func(t *testing.T, res *protocol.InitializeResult, _ *Plugin) {
				require.NotNil(t, res, "result must be returned")
				require.NotNil(t, res.PluginInfo, "plugin info must be set")
				assert.Equal(t, Name, res.PluginInfo.Name)
				assert.True(t, res.Capabilities.BuildProvider, "build provider capability must be declared")
			},
		},
		{
			name: "initialize without config gets a default build",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err, "Initialize should not return an error")
			},
			checkResult: func(t *testing.T, res *protocol.InitializeResult, plugin *Plugin) {
				require.NotNil(t, res, "result must be returned")
				require.NotNil(t, plugin.config, "plugin config must be initialized")
				assert.Len(t, plugin.config.Builds, 1, "expected a synthesized default build")
			},
		},
		{
			name: "initialize with project seeds the build binary name",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace, Project: "myapp"},
			checkError: func(t *testing.T, err error) {
				require.NoError(t, err, "Initialize should not return an error")
			},
			checkResult: func(t *testing.T, _ *protocol.InitializeResult, plugin *Plugin) {
				require.NotNil(t, plugin.config, "plugin config must be initialized")
				require.Len(t, plugin.config.Builds, 1)
				assert.Equal(t, "myapp", plugin.config.Builds[0].Binary)
			},
		},
		{
			name: "invalid configuration",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace, Config: []any{1, 2, 3}},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject an invalid config")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "invalid plugin configuration", respErr.Message)
			},
		},
		{
			name:   "missing workspace path",
			params: &protocol.InitializeParams{},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject a missing workspace path")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "missing workspace path", respErr.Message)
			},
		},
		{
			name:   "workspace path does not exist",
			params: &protocol.InitializeParams{WorkspacePath: defaultWorkspace},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject a nonexistent workspace path")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "workspace path doesn't exist", respErr.Message)
			},
		},
		{
			name: "duplicate build ids are rejected",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{
				WorkspacePath: defaultWorkspace,
				Project:       "myapp",
				Config: map[string]any{"builds": []any{
					map[string]any{"id": "app"},
					map[string]any{"id": "app"},
				}},
			},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject duplicate build ids")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "invalid plugin configuration", respErr.Message)
				data, ok := respErr.Data.(string)
				require.True(t, ok, "error data must carry the validation details")
				assert.Contains(t, data, `builds[1]: duplicate build id "app", first seen at builds[0]`)
			},
		},
		{
			name: "invalid target is rejected",
			setup: func(t *testing.T, fs afero.Fs) {
				require.NoError(t, fs.MkdirAll(defaultWorkspace, 0o755))
			},
			params: &protocol.InitializeParams{
				WorkspacePath: defaultWorkspace,
				Project:       "myapp",
				Config: map[string]any{"builds": []any{
					map[string]any{"targets": []any{
						map[string]any{"goos": "plan9", "goarch": "amd64"},
					}},
				}},
			},
			checkError: func(t *testing.T, err error) {
				require.Error(t, err, "Initialize must reject an invalid target")
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr, "error must be a protocol response error")
				assert.Equal(t, protocol.ErrorCode(jsonrpc2.CodeInvalidParams), respErr.Code)
				assert.Equal(t, "invalid plugin configuration", respErr.Message)
				data, ok := respErr.Data.(string)
				require.True(t, ok, "error data must carry the validation details")
				assert.Contains(t, data, `targets[0]: goos: unsupported goos "plan9"`)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// prepare workspace
			fs := afero.NewMemMapFs()
			if tt.setup != nil {
				tt.setup(t, fs)
			}

			plugin := &Plugin{fs: fs}
			res, err := plugin.Initialize(t.Context(), tt.params)

			if tt.checkError != nil {
				tt.checkError(t, err)
			} else {
				require.NoError(t, err, "Initialize should not return an error")
			}
			if tt.checkResult != nil {
				tt.checkResult(t, res, plugin)
			}
		})
	}
}

func TestCreateBuildJobs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		build       Build
		setup       func(t *testing.T, build *Build)
		checkResult func(t *testing.T, jobs []BuildJob)
	}{
		{
			name: "duplicate flags from the user config are dropped",
			build: Build{
				Command: "build",
				Tool:    "go",
				Binary:  "app",
				Flags:   []string{"-tags=x", "-ldflags=-s", "-gcflags=-N", "-race", "-v"},
				Tags:    []string{"tag1", "tag2"},
				Gcflags: []string{"-N"},
				Targets: []Target{{Goos: "linux", Goarch: "amd64"}},
			},
			checkResult: func(t *testing.T, jobs []BuildJob) {
				require.Len(t, jobs, 1)
				assert.Equal(
					t,
					[]string{
						"go",
						"build",
						"-race",
						"-v",
						"-o",
						"/dist/linux-amd64/app",
						"-tags",
						"tag1,tag2",
						"-gcflags",
						"-N",
						"-ldflags",
						"-s -w -X main.version={{.Version}} -X main.commit={{.FullCommit}} -X main.date={{.Now}} -X main.builtBy=goship",
					},
					jobs[0].Cmd.Args,
				)
				assert.Equal(t, protocol.Artifact{
					Name:   "app",
					Path:   "/dist/linux-amd64/app",
					OS:     "linux",
					Arch:   "amd64",
					Target: "linux-amd64",
					Type:   protocol.ArtifactTypeBinary,
				}, jobs[0].Artifact)
			},
		},
		{
			name: "one job per target with correct association",
			build: Build{
				Command: "build",
				Tool:    "go",
				Binary:  "app",
				Flags:   []string{"-tags=x", "-ldflags=-s", "-race"},
				Tags:    []string{"tag1", "tag2"},
				Goos:    []Goos{"linux", "windows"},
				Goarch:  []Goarch{"amd64"},
			},
			checkResult: func(t *testing.T, jobs []BuildJob) {
				require.Len(t, jobs, 2)
				assert.Equal(t, Target{Goos: "linux", Goarch: "amd64", Goamd64: "v1"}, jobs[0].Target)
				assert.Equal(t, Target{Goos: "windows", Goarch: "amd64", Goamd64: "v1"}, jobs[1].Target)
			},
		},
		{
			name: "commands are prepared per target",
			build: Build{
				Command: "build",
				Tool:    "go",
				Binary:  "app",
				Dir:     "cmd/app",
				Main:    "./main",
				Env:     []string{"FOO=bar"},
				Flags:   []string{"-tags=x", "-ldflags=-s"},
				Tags:    []string{"tag1", "tag2"},
				Gcflags: []string{"-N"},
				Ldflags: []string{"-s -w"},
				Targets: []Target{
					{Goos: "linux", Goarch: "amd64", Goamd64: "v1"},
					{Goos: "windows", Goarch: "amd64", Goamd64: "v1"},
				},
			},
			checkResult: func(t *testing.T, jobs []BuildJob) {
				require.Len(t, jobs, 2)

				linux := jobs[0].Cmd
				assert.Equal(t, "go", filepath.Base(linux.Path))
				assert.Equal(t, []string{"go", "build"}, linux.Args[:2])
				assert.Contains(t, linux.Args, "/dist/linux-amd64-v1/app")
				assert.Equal(t, "/workspace/cmd/app", linux.Dir)
				assert.Contains(t, linux.Env, "FOO=bar")
				assert.Equal(t, []string{"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1"}, linux.Env[len(linux.Env)-3:])

				windows := jobs[1].Cmd
				assert.Equal(t, "go", filepath.Base(windows.Path))
				assert.Contains(t, windows.Args, "/dist/windows-amd64-v1/app.exe")
				assert.Equal(t, "/workspace/cmd/app", windows.Dir)
				assert.Equal(t, []string{"GOOS=windows", "GOARCH=amd64", "GOAMD64=v1"}, windows.Env[len(windows.Env)-3:])

				assert.Equal(t, "app", jobs[0].Artifact.Name)
				assert.Equal(t, "app.exe", jobs[1].Artifact.Name)
				assert.Equal(t, "linux-amd64-v1", jobs[0].Artifact.Target)
				assert.Equal(t, "windows-amd64-v1", jobs[1].Artifact.Target)
			},
		},
		{
			name: "absolute build dir passes through",
			build: Build{
				Command: "build",
				Tool:    "go",
				Binary:  "app",
				Dir:     "/absolute/dir",
				Targets: []Target{{Goos: "linux", Goarch: "amd64"}},
			},
			checkResult: func(t *testing.T, jobs []BuildJob) {
				require.Len(t, jobs, 1)
				assert.Equal(t, "/absolute/dir", jobs[0].Cmd.Dir)
			},
		},
		{
			name: "empty target list produces no jobs",
			build: Build{
				Command: "build",
				Tool:    "go",
				Binary:  "app",
				Targets: []Target{},
			},
			setup: func(_ *testing.T, _ *Build) {},
			checkResult: func(t *testing.T, jobs []BuildJob) {
				assert.Empty(t, jobs)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if tt.setup != nil {
				tt.setup(t, &tt.build)
			} else {
				tt.build.ResolveDefaults("")
			}
			plugin := &Plugin{workspace: "/workspace"}
			jobs := plugin.createBuildJobs(t.Context(), tt.build, "/dist")
			for i := range jobs {
				require.NotNil(t, jobs[i].Stdout)
				require.NotNil(t, jobs[i].Stderr)
				assert.Same(t, jobs[i].Stdout, jobs[i].Cmd.Stdout)
				assert.Same(t, jobs[i].Stderr, jobs[i].Cmd.Stderr)
			}
			tt.checkResult(t, jobs)
		})
	}
}

func TestBuildCapsWorkersAtParallelism(t *testing.T) {
	t.Parallel()

	const parallelism = 2
	const jobsPerBuild = 6

	plugin := &Plugin{
		workspace: "/workspace",
		config: &Config{
			Builds: []Build{{
				Command: "build",
				Tool:    "go",
				Binary:  "app",
				Targets: []Target{
					{Goos: "linux", Goarch: "amd64"},
					{Goos: "linux", Goarch: "arm64"},
					{Goos: "windows", Goarch: "amd64"},
					{Goos: "darwin", Goarch: "amd64"},
					{Goos: "darwin", Goarch: "arm64"},
					{Goos: "freebsd", Goarch: "amd64"},
				},
			}},
		},
	}

	var (
		mu   sync.Mutex
		peak int
		live int
	)
	plugin.run = func(_ *exec.Cmd) error {
		mu.Lock()
		live++
		if live > peak {
			peak = live
		}
		mu.Unlock()
		time.Sleep(time.Millisecond)
		mu.Lock()
		live--
		mu.Unlock()
		return nil
	}
	jobs := plugin.createBuildJobs(t.Context(), plugin.config.Builds[0], "/dist")
	require.Len(t, jobs, jobsPerBuild)

	pool := NewJobExecutorPool(parallelism, plugin.run, &TestDoubleLogger{})
	result, err := pool.Execute(t.Context(), jobs)
	require.NoError(t, err)
	require.Len(t, result, jobsPerBuild)
	assert.LessOrEqual(t, peak, parallelism, "the pool must cap concurrency at the passed parallelism")
}

func TestBuild_RendersTemplatesFromTemplateModel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		ldflags     string
		model       protocol.TemplateModel
		checkResult func(t *testing.T, err error, plugin *Plugin)
	}{
		{
			name:    "templated ldflags are rendered before jobs are built",
			ldflags: "-X main.version={{ .Version }}",
			model:   protocol.TemplateModel{Version: "v9.9.9"},
			checkResult: func(t *testing.T, err error, plugin *Plugin) {
				require.NoError(t, err)
				assert.Equal(t, "-X main.version=v9.9.9", plugin.config.Builds[0].Ldflags[0])
			},
		},
		{
			name:    "invalid template fails the build request",
			ldflags: "-X main.version={{ broken",
			model:   protocol.TemplateModel{Version: "v9.9.9"},
			checkResult: func(t *testing.T, err error, _ *Plugin) {
				require.Error(t, err)
				var respErr protocol.ResponseError
				require.ErrorAs(t, err, &respErr)
				assert.Contains(t, fmt.Sprint(respErr.Data), "ldflags[0]")
			},
		},
		{
			name:    "zero-value model leaves templates rendering empty",
			ldflags: "-X main.version={{ .Version }}",
			model:   protocol.TemplateModel{},
			checkResult: func(t *testing.T, err error, plugin *Plugin) {
				require.NoError(t, err)
				assert.Equal(t, "-X main.version=", plugin.config.Builds[0].Ldflags[0])
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fs := afero.NewMemMapFs()
			plugin := &Plugin{
				fs: fs,
				config: &Config{Builds: []Build{{
					Ldflags: []string{tt.ldflags},
				}}},
				run: func(_ *exec.Cmd) error { return nil },
			}
			params := &protocol.BuildParams{DistDir: "/dist", Template: tt.model}

			result, err := plugin.Build(t.Context(), params)

			tt.checkResult(t, err, plugin)
			if err != nil {
				assert.Nil(t, result, "no result must be returned when rendering fails")
			}
		})
	}
}
