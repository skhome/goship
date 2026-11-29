package step

import (
	"cmp"
	"context"
	"errors"
	"log/slog"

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
		log:      settings.Logger().With(slog.String("step", "version")),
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

	version := &Version{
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
		version.Committer = convertIdentity(result.Committer)
		version.Author = convertIdentity(result.Author)
		version.Tagger = convertIdentity(result.Tagger)

		s.log.InfoContext(ctx, "version detetected", versionLogFields(p, version)...)

		break
	}

	if version.CurrentVersion == "" {
		if !s.settings.Snapshot {
			return ErrNoVersionDetected
		}
		s.log.WarnContext(ctx, "ignoring not having a version because this is snapshot")
	}

	return nil
}

func convertIdentity(id *protocol.Identity) *Identity {
	if id == nil {
		return nil
	}
	return &Identity{
		Name:  id.Name,
		Email: id.Email,
		When:  id.When,
	}
}

func versionLogFields(p VersionProvider, version *Version) []any {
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
