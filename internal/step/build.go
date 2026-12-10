package step

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewBuildStep

// BuildProvider is a plugin that provides the capability to build the project into binary artifacts.
type BuildProvider interface {
	plugin.Identity
	// IsBuildProvider returns wether this plugin provides the capability to compile source code in
	// the workspace into binary artifacts.
	IsBuildProvider() bool
	// Build sends the `build/build` request to the plugin to compile the source in the
	// workspace into binary artifacts written to the distribution directory.
	Build(ctx context.Context, params *protocol.BuildParams) (*protocol.BuildResult, error)
}

// BuildStep builds the project artifacts by invoking the pipeline plugins.
type BuildStep struct {
	log       *slog.Logger
	providers []BuildProvider
	context   *PipelineContext
	project   string
}

// NewBuildStep implements [ProviderFunc].
func NewBuildStep(settings *cli.EnvSettings, plugins []any, pipelineContext *PipelineContext) Step {
	step := &BuildStep{
		log:     settings.Logger(),
		context: pipelineContext,
		project: settings.Config.Project,
	}
	for _, p := range plugins {
		if bp, ok := p.(BuildProvider); ok {
			step.providers = append(step.providers, bp)
		}
	}
	return step
}

// Execute invokes the build providers in turn to produce the build artifacts.
func (s *BuildStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	var totalArtifacts int
	for _, p := range s.providers {
		if !p.IsBuildProvider() {
			s.log.DebugContext(ctx, "plugin does not provide build capabilities", slog.String("plugin", p.Name()))
			continue
		}

		s.log.InfoContext(ctx, "building artifacts", slog.String("plugin", p.Name()))
		template := s.context.TemplateModel
		template.ProjectName = cmp.Or(template.ProjectName, s.project)
		template.Dist = s.context.DistDir
		result, err := p.Build(ctx, &protocol.BuildParams{
			DistDir:     s.context.DistDir,
			Parallelism: s.context.Parallelism,
			Template:    template,
		})
		if err != nil {
			return fmt.Errorf("build failed for plugin %q: %w", p.Name(), err)
		}
		totalArtifacts += len(result.Artifacts)
		s.log.InfoContext(ctx, "build finished", slog.String("plugin", p.Name()), slog.Int("artifacts", len(result.Artifacts)))
	}
	if len(s.providers) == 0 {
		s.log.WarnContext(ctx, "no plugin provides build capabilities")
	} else if totalArtifacts == 0 {
		s.log.WarnContext(ctx, "build providers produced no artifacts")
	}

	return nil
}
