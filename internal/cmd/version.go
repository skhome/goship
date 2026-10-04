package cmd

import (
	"fmt"
	"log/slog"
)

type VersionInfo struct {
	Description  string
	Version      string
	GitCommit    string
	GitTreeState string
	Date         string
	BuiltBy      string
}

func (v VersionInfo) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("version", v.Version),
		slog.String("commit", v.GitCommit),
		slog.String("treeState", v.GitTreeState),
		slog.String("date", v.Date),
		slog.String("builtBy", v.BuiltBy),
	)
}

func (v VersionInfo) String() string {
	return fmt.Sprintf("%s (%s)", v.Version, v.GitCommit)
}
