package cmd

import (
	"context"
	"os"
	"path/filepath"

	"charm.land/fang/v2"
)

func Execute(version VersionInfo, exit func(int), args []string) {
	basename := filepath.Base(args[0])
	root := NewRootCommand(basename)

	if err := fang.Execute(
		context.Background(),
		root.Command,
		fang.WithVersion(version.Version),
		fang.WithCommit(version.GitCommit),
		fang.WithNotifySignal(os.Interrupt, os.Kill),
		fang.WithColorSchemeFunc(fang.AnsiColorScheme),
	); err != nil {
		exit(1)
	}
}
