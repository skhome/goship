package step

import (
	"context"

	"github.com/skhome/goship/internal/cli"
	"github.com/skhome/goship/internal/config"
	"github.com/skhome/goship/internal/plugin"
)

type Step interface {
	Execute(ctx context.Context) error
}

type ProviderFunc func(config *config.Config, settings *cli.EnvSettings, plugins []plugin.Interface) Step
