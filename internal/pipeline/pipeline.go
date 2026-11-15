package pipeline

import (
	"context"
	"errors"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/plugin"
	_ "github.com/skhome/goship/internal/plugin/builtin/golang" // register golang plugin
	"github.com/skhome/goship/internal/step"
)

type Pipeline struct {
	plugins []*plugin.Plugin
	steps   []step.Step
}

// New creates a new pipeline with the given plugin configurations.
func New(ctx context.Context, conf *config.Config, settings *cli.EnvSettings, stepProviders []step.ProviderFunc) (*Pipeline, error) {
	pipeline := new(Pipeline)

	for _, pc := range conf.Plugins {
		var p *plugin.Plugin

		// try to connect plugin according to configuration
		if pc.External != nil {
			var err error
			p, err = plugin.NewExternalPlugin(ctx, nil, pc.External.Command, pc.External.Args)
			if err != nil {
				return nil, errors.Join(err, pipeline.unwind(ctx))
			}
		} else {
			handler, err := plugin.GetBuiltinPluginHandler(pc.Name)
			if err != nil {
				return nil, errors.Join(err, pipeline.unwind(ctx))
			}
			p = plugin.NewBuiltinPlugin(ctx, nil, handler)
		}

		// initialize plugin
		if err := p.Initialize(ctx, settings.WorkspaceDir, pc.Extra); err != nil {
			return nil, errors.Join(err, p.Close(), pipeline.unwind(ctx))
		}

		pipeline.plugins = append(pipeline.plugins, p)
	}

	// create and initialize the pipeline steps
	for _, provider := range stepProviders {
		pipeline.steps = append(pipeline.steps, provider(conf, settings, pipeline.plugins))
	}

	return pipeline, nil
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

// Close terminates all plugins in the pipeline and returns any errors encountered during the process.
func (p *Pipeline) Close() error {
	var errs []error
	for _, pl := range p.plugins {
		if err := pl.Close(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// Shutdown asks all plugins to shut down so that they can clean up their resources.
func (p *Pipeline) Shutdown(ctx context.Context) {
	for _, pl := range p.plugins {
		pl.Shutdown(ctx)
	}
}

// unwind shuts down all plugins and closes their connections,
// returning any errors encountered during the process.
func (p *Pipeline) unwind(ctx context.Context) error {
	p.Shutdown(ctx)
	return p.Close()
}
