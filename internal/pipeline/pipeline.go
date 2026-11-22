package pipeline

import (
	"context"
	"errors"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/plugin"
	_ "github.com/skhome/goship/internal/plugin/builtin/golang" // register golang plugin
	"github.com/skhome/goship/internal/step"
)

type Pipeline struct {
	plugins  []plugin.Interface
	steps    []step.Step
	settings *cli.EnvSettings
}

// NewBuildPipeline creates the standard build pipeline.
// When clean is true, a distribution clean step is prepended so artifacts from prior runs are removed first.
func NewBuildPipeline(ctx context.Context, settings *cli.EnvSettings, clean bool) (*Pipeline, error) {
	steps := make([]step.ProviderFunc, 0, 5)
	if clean {
		steps = append(steps, step.NewDistCleanStep)
	}
	steps = append(steps,
		step.NewCheckWorkspaceStep,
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

	logger := settings.Logger()

	// create and connect plugins
	for _, pc := range settings.Config().Plugins {
		var p *plugin.Plugin
		if pc.External != nil {
			var err error
			p, err = plugin.NewExternalPlugin(ctx, pc.Extra, nil, pc.External.Command, pc.External.Args, logger)
			if err != nil {
				return nil, errors.Join(err, pipeline.Shutdown(ctx))
			}
		} else {
			handler, err := plugin.GetBuiltinPluginHandler(pc.Name)
			if err != nil {
				return nil, errors.Join(err, pipeline.Shutdown(ctx))
			}
			p = plugin.NewBuiltinPlugin(ctx, pc.Extra, nil, handler, logger)
		}
		pipeline.plugins = append(pipeline.plugins, p)
	}

	// create pipeline steps
	for _, provider := range stepProviders {
		pipeline.steps = append(pipeline.steps, provider(settings, pipeline.plugins))
	}

	return pipeline, nil
}

// Initialize sends the `initialize` request to all plugins in the pipeline.
func (p *Pipeline) Initialize(ctx context.Context) error {
	for _, pl := range p.plugins {
		if err := pl.Initialize(ctx, p.settings.Workspace()); err != nil {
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
