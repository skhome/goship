package golang

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sourcegraph/jsonrpc2"
	"github.com/spf13/afero"

	"github.com/skhome/goship/api/plugin/protocol"
)

const Name = "go"

type runFunc func(cmd *exec.Cmd) error

type Plugin struct {
	fs        afero.Fs
	workspace string
	config    *Config
	run       runFunc
	handler   *protocol.Handler
}

// NewPluginHandler creates a new protocol.Handler for the Go plugin.
func NewPluginHandler(fs afero.Fs) *protocol.Handler {
	p := &Plugin{
		fs: fs,
		run: func(cmd *exec.Cmd) error {
			return cmd.Run()
		},
	}

	h := &protocol.Handler{
		// lifecycle messages
		Initialize: p.Initialize,
		Shutdown:   p.Shutdown,
		Exit:       p.Exit,
		// build
		Build: p.Build,
	}
	p.handler = h

	return h
}

// Initialize handles the `initialize` message for the plugin.
func (p *Plugin) Initialize(_ context.Context, params *protocol.InitializeParams) (*protocol.InitializeResult, error) {
	workspace, err := resolveAndValidateDirectory(p.fs, "workspace", params.WorkspacePath)
	if err != nil {
		return nil, err
	}
	p.workspace = workspace

	cfg, err := configFromAny(params.Config)
	if err != nil {
		return nil, protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid plugin configuration", err.Error())
	}
	cfg.ResolveDefaults(params.Project)
	if err := cfg.Validate(); err != nil {
		return nil, protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid plugin configuration", err.Error())
	}
	p.config = cfg

	return &protocol.InitializeResult{
		PluginInfo: &protocol.PluginInfo{
			Name: Name,
		},
		Capabilities: protocol.PluginCapabilities{
			BuildProvider: true,
		},
	}, nil
}

// Shutdown handles the `shutdown` message for the plugin.
func (p *Plugin) Shutdown(_ context.Context) error {
	return nil
}

// Exit handles the `exit` notification for the plugin.
func (p *Plugin) Exit(_ context.Context) {
}

// Build handles the `build/build` message for the plugin.
func (p *Plugin) Build(ctx context.Context, params *protocol.BuildParams) (*protocol.BuildResult, error) {
	if err := p.config.RenderTemplates(params.Template); err != nil {
		return nil, protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid template in plugin configuration", err.Error())
	}
	pool := NewJobExecutorPool(params.Parallelism, p.run, p.handler)
	var artifacts []protocol.Artifact
	for i := range p.config.Builds {
		build := p.config.Builds[i]
		jobs := p.createBuildJobs(ctx, build, params.DistDir)
		produced, err := pool.Execute(ctx, jobs)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, produced...)
	}

	return &protocol.BuildResult{Artifacts: artifacts}, nil
}

// createBuildJobs constructs one build job per target of the build.
// The commands are fully prepared but not executed; a job runner
// executes them later via the run hook and reads the attached output buffers.
func (p *Plugin) createBuildJobs(ctx context.Context, build Build, distDir string) []BuildJob {
	jobs := make([]BuildJob, 0, len(build.Targets))
	for i := range build.Targets {
		jobs = append(jobs, newBuildJob(ctx, p.workspace, build, build.Targets[i], distDir))
	}
	return jobs
}

type BuildJob struct {
	Target    Target
	Workspace string
	Cmd       *exec.Cmd
	Stdout    *bytes.Buffer
	Stderr    *bytes.Buffer
	Artifact  protocol.Artifact
}

// newBuildJob constructs a new build job with a prepared command for a single target.
func newBuildJob(ctx context.Context, workspace string, build Build, target Target, distDir string) BuildJob {
	binary := build.Binary
	if target.Goos == osWindows {
		binary += ".exe"
	}

	args := append([]string{build.Command}, filterFlags(build.Flags)...)
	outPath := filepath.Join(distDir, target.String(), binary)
	args = append(args, "-o", outPath)
	if len(build.Tags) > 0 {
		args = append(args, "-tags", strings.Join(build.Tags, ","))
	}
	if len(build.Gcflags) > 0 {
		args = append(args, "-gcflags", strings.Join(build.Gcflags, " "))
	}
	if len(build.Ldflags) > 0 {
		args = append(args, "-ldflags", strings.Join(build.Ldflags, " "))
	}
	if build.Main != "" {
		args = append(args, build.Main)
	}

	cmd := exec.CommandContext(ctx, build.Tool, args...)
	if filepath.IsAbs(build.Dir) {
		cmd.Dir = build.Dir
	} else {
		cmd.Dir = filepath.Join(workspace, build.Dir)
	}
	cmd.Env = append(append(os.Environ(), build.Env...), target.Env()...)

	stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
	cmd.Stdout, cmd.Stderr = stdout, stderr

	return BuildJob{
		Target:    target,
		Workspace: workspace,
		Cmd:       cmd,
		Stdout:    stdout,
		Stderr:    stderr,
		Artifact: protocol.Artifact{
			Name:   binary,
			Path:   filepath.Join(distDir, target.String(), binary),
			OS:     target.Goos,
			Arch:   target.Goarch,
			Target: target.String(),
			Type:   protocol.ArtifactTypeBinary,
		},
	}
}

// filterFlags drops user-supplied flags that are emitted by the job
// construction itself, so that they cannot override the generated build
// command. Reserved flags are compared by their name before the first
// "=", so that "-tags=a,b" and "-tags" are treated alike.
func filterFlags(flags []string) []string {
	reserved := []string{
		"-o", "-tags", "-gcflags", "-ldflags",
	}
	filtered := make([]string, 0, len(flags))
	for _, flag := range flags {
		name, _, _ := strings.Cut(flag, "=")
		if slices.Contains(reserved, name) {
			continue
		}
		filtered = append(filtered, flag)
	}
	return filtered
}

// configFromAny decodes the configuration passed by the host into a [Config].
// The value travels through the JSON-RPC buffer, so it arrives as a decoded map,
// and may also be nil when the host passed no configuration.
func configFromAny(raw any) (*Config, error) {
	cfg := &Config{}
	if raw == nil {
		return cfg, nil
	}

	data, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// resolveAndValidateDirectory reports a protocol error unless path is an existing directory on the given filesystem.
// The name is used to identify the validated path in the error messages.
func resolveAndValidateDirectory(fs afero.Fs, name, path string) (string, error) {
	if path == "" {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "missing "+name+" path", nil)
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid "+name+" path", err.Error())
	}

	exists, err := afero.Exists(fs, absPath)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid "+name+" path", err.Error())
	}
	if !exists {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, name+" path doesn't exist", nil)
	}

	isDir, err := afero.IsDir(fs, absPath)
	if err != nil {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, "invalid "+name+" path", err.Error())
	}
	if !isDir {
		return "", protocol.NewResponseError(jsonrpc2.CodeInvalidParams, name+" path is not a directory", nil)
	}

	return absPath, nil
}
