package main

import (
	"os"

	"github.com/skhome/gossip/internal/cmd"
)

var (
	version   string
	commit    string
	treeState string
	date      string
	builtBy   string
)

func main() {
	version := cmd.VersionInfo{
		Version:      version,
		GitCommit:    commit,
		GitTreeState: treeState,
		Date:         date,
		BuiltBy:      builtBy,
	}
	cmd.Execute(version, os.Exit, os.Args)
}
