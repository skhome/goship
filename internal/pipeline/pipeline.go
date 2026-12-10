package pipeline

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
	"github.com/skhome/goship/internal/step"
)

type Pipeline struct {
	plugins  []plugin.Lifecycle
	steps    []step.Step
	settings *cli.EnvSettings
	ctx      *step.PipelineContext
}

// NewBuildPipeline creates the standard build pipeline.
func NewBuildPipeline(ctx context.Context, settings *cli.EnvSettings) (*Pipeline, error) {
	steps := make([]step.ProviderFunc, 0, 5)
	if settings.Clean {
		steps = append(steps, step.NewDistCleanStep)
	}
	steps = append(steps,
		step.NewDistCheckStep,
		step.NewDetectVersionStep,
		step.NewMetadataStep,
		step.NewBuildStep,
	)
	return New(ctx, settings, steps)
}

// New creates a new pipeline with the given plugin configurations.
func New(ctx context.Context, settings *cli.EnvSettings, stepProviders []step.ProviderFunc) (*Pipeline, error) {
	pipeline := new(Pipeline)
	pipeline.settings = settings
	pipeline.ctx = step.NewPipelineContext()
	pipeline.ctx.ProjectName = cmp.Or(settings.Config.Project, filepath.Base(settings.Workspace))
	pipeline.ctx.Parallelism = settings.Parallelism
	pipeline.ctx.TemplateModel = protocol.TemplateModel{
		ProjectName: pipeline.ctx.ProjectName,
		IsSnapshot:  settings.Snapshot,
		Now:         time.Now().UTC().Format(time.RFC3339),
	}

	logger := settings.Logger()
	var plugins []any

	// create and connect plugins
	for _, pc := range settings.Config.Plugins {
		var p *plugin.Plugin
		plogger := logger.With(slog.String("plugin", pc.Name))
		if pc.External != nil {
			var err error
			p, err = plugin.NewExternalPlugin(ctx, pc.Extra, settings.Config.Project, pc.External.Command, pc.External.Args, plogger)
			if err != nil {
				return nil, errors.Join(err, pipeline.Shutdown(ctx))
			}
		} else {
			handler, err := settings.PluginRegistry.Handler(pc.Name)
			if err != nil {
				return nil, errors.Join(err, pipeline.Shutdown(ctx))
			}
			p = plugin.NewBuiltinPlugin(ctx, pc.Extra, settings.Config.Project, handler, plogger)
		}
		plugins = append(plugins, p)
		pipeline.plugins = append(pipeline.plugins, p) // store lifecycle reference
	}

	// create pipeline steps
	for _, provider := range stepProviders {
		pipeline.steps = append(pipeline.steps, provider(settings, plugins, pipeline.ctx))
	}

	return pipeline, nil
}

// PipelineContext returns the shared context passed into all pipeline steps.
func (p *Pipeline) PipelineContext() *step.PipelineContext {
	return p.ctx
}

// Initialize sends the `initialize` request to all plugins in the pipeline.
func (p *Pipeline) Initialize(ctx context.Context) error {
	for _, pl := range p.plugins {
		if err := pl.Initialize(ctx, p.settings.Workspace, p.settings.IsVerbose()); err != nil {
			return err
		}
	}
	return nil
}

// Run executes the pipeline steps in order.
// If any step returns an error, the execution stops and the error is returned.
func (p *Pipeline) Run(ctx context.Context) error {
	for _, s := range p.steps {
		if err := s.Execute(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Shutdown terminates the pipeline and all plugins and returns any errors encountered during the process.
func (p *Pipeline) Shutdown(ctx context.Context) error {
	var errs []error
	for _, pl := range p.plugins {
		pl.Shutdown(ctx)
		pl.Exit(ctx)
		if err := pl.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
