package commands

import (
	"context"
	"os"
	"path/filepath"

	"charm.land/fang/v2"
	"github.com/skhome/gossip/api/version"
)

func Execute(buildInfo *version.Info, exit func(int), args []string) {
	basename := filepath.Base(args[0])
	root := NewRootCommand(basename)

	if err := fang.Execute(
		context.Background(),
		root.Command,
		fang.WithVersion(buildInfo.Version),
		fang.WithCommit(buildInfo.GitCommit),
		fang.WithNotifySignal(os.Interrupt, os.Kill),
		fang.WithColorSchemeFunc(fang.AnsiColorScheme),
	); err != nil {
		exit(1)
	}
}
