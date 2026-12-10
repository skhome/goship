package step

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Masterminds/semver/v3"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewDetectVersionStep

// ErrNoVersionDetected is returned when no version could be obtained from settings or any plugin.
var ErrNoVersionDetected = errors.New("no version detected")

type VersionProvider interface {
	plugin.Identity
	// IsVersionProvider returns wether this plugin provides version control system metadata about the current workspace.
	IsVersionProvider() bool
	// Version sends the `prepare/version` request to the plugin to collect version information about the workspace.
	Version(ctx context.Context) (*protocol.VersionResult, error)
}

// DetectVersionStep detects the current and previous version of the project and parses them into semver format.
type DetectVersionStep struct {
	log      *slog.Logger
	settings *cli.EnvSettings
	plugins  []VersionProvider
	context  *PipelineContext
}

// NewDetectVersionStep implements [ProviderFunc].
func NewDetectVersionStep(settings *cli.EnvSettings, plugins []any, results *PipelineContext) Step {
	step := &DetectVersionStep{
		log:      settings.Logger(),
		settings: settings,
		context:  results,
	}
	for _, p := range plugins {
		if vp, ok := p.(VersionProvider); ok {
			step.plugins = append(step.plugins, vp)
		}
	}
	return step
}

// Execute detects the current and previous version of the project into semver, preferring the values
// provided in the settings over any version data reported by plugins.
func (s *DetectVersionStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "detecting current and previous version")

	version := &protocol.VersionData{
		CurrentVersion:  s.settings.CurrentVersion,
		PreviousVersion: s.settings.PreviousVersion,
	}
	s.context.Version = version

	for _, p := range s.plugins {
		if !p.IsVersionProvider() {
			s.log.DebugContext(ctx, "plugin does not provide version", slog.String("plugin", p.Name()))
			continue
		}

		s.log.DebugContext(ctx, "call version", slog.String("plugin", p.Name()))
		result, err := p.Version(ctx)
		if err != nil {
			s.log.WarnContext(ctx, "version provider failed, trying next", slog.String("plugin", p.Name()), slog.String("error", err.Error()))
			continue
		}

		version.CurrentVersion = cmp.Or(version.CurrentVersion, result.CurrentVersion)
		version.PreviousVersion = cmp.Or(version.PreviousVersion, result.PreviousVersion)
		version.Commit = result.Commit
		version.Branch = result.Branch
		version.Tag = result.Tag
		version.Dirty = result.Dirty
		version.Committer = result.Committer
		version.Author = result.Author
		version.Tagger = result.Tagger

		s.log.InfoContext(ctx, "version detetected", versionLogFields(p, version)...)

		break
	}

	if version.CurrentVersion == "" {
		if !s.settings.Snapshot {
			return ErrNoVersionDetected
		}
		s.log.WarnContext(ctx, "ignoring not having a version because this is snapshot")
	}

	s.fillTemplateModel(version)

	return nil
}

// fillTemplateModel adds the detected version data to the template model of
// the pipeline context. Each field is only written when the detected data
// actually carries a value, so run-wide fields seeded by the pipeline are kept.
func (s *DetectVersionStep) fillTemplateModel(version *protocol.VersionData) {
	model := &s.context.TemplateModel

	model.Version = cmp.Or(model.Version, version.CurrentVersion)
	model.PreviousTag = cmp.Or(model.PreviousTag, version.PreviousVersion)
	model.Branch = cmp.Or(model.Branch, version.Branch)
	model.Tag = cmp.Or(model.Tag, version.Tag)
	model.FullCommit = cmp.Or(model.FullCommit, version.Commit)
	model.ShortCommit = cmp.Or(model.ShortCommit, shortCommit(version.Commit))
	if version.Committer != nil {
		model.Committer = protocolIdentity(version.Committer)
	}
	if version.Author != nil {
		model.Author = protocolIdentity(version.Author)
	}
	if version.Tagger != nil {
		model.Tagger = protocolIdentity(version.Tagger)
	}

	if version.Dirty {
		model.WorktreeState = "dirty"
		model.IsWorktreeDirty = true
	} else {
		model.WorktreeState = "clean"
		model.IsWorktreeClean = true
	}
	if version.CurrentVersion != "" {
		model.IsRelease = true
		if parsed, err := semver.NewVersion(version.CurrentVersion); err == nil {
			model.Major = int(parsed.Major())
			model.Minor = int(parsed.Minor())
			model.Patch = int(parsed.Patch())
			model.Prerelease = parsed.Prerelease()
			model.RawVersion = fmt.Sprintf("%d.%d.%d", parsed.Major(), parsed.Minor(), parsed.Patch())
		}
	}
}

// shortCommit abbreviates a full commit identifier to seven characters.
// It returns the value unchanged when it is shorter than that.
func shortCommit(commit string) string {
	if len(commit) <= 7 {
		return commit
	}
	return commit[:7]
}

// protocolIdentity converts an optional identity into its template form.
func protocolIdentity(id *protocol.Identity) protocol.Identity {
	if id == nil {
		return protocol.Identity{}
	}
	return protocol.Identity{
		Name:  id.Name,
		Email: id.Email,
		When:  id.When,
	}
}

func versionLogFields(p VersionProvider, version *protocol.VersionData) []any {
	var fields []any
	fields = append(fields, slog.String("plugin", p.Name()))
	if version.CurrentVersion != "" {
		fields = append(fields, slog.String("current", version.CurrentVersion))
	}
	if version.PreviousVersion != "" {
		fields = append(fields, slog.String("previous", version.PreviousVersion))
	}
	if version.Commit != "" {
		fields = append(fields, slog.String("commit", version.Commit))
	}
	if version.Branch != "" {
		fields = append(fields, slog.String("branch", version.Branch))
	}
	return fields
}
