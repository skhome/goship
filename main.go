package main

import (
	"os"
	"runtime"

	apiversion "github.com/skhome/gossip/api/version"
	"github.com/skhome/gossip/commands"
)

var (
	version      string
	commit       string
	treeState    string
	platform     = runtime.GOOS
	architecture = runtime.GOARCH
)

func main() {
	buildInfo := apiversion.GetVersionInfo(
		apiversion.WithApplicationDetails("gossip", "release management tool"),
		apiversion.WithPlatformArchitecture(platform, architecture),
		func(info *apiversion.Info) {
			if version != "" {
				info.Version = version
			}
			if commit != "" {
				info.GitCommit = commit
			}
			if treeState != "" {
				info.GitTreeState = treeState
			}
		},
	)
	commands.Execute(buildInfo, os.Exit, os.Args)
}
