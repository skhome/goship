package version

import (
	"cmp"
	"fmt"
	"runtime"
	"runtime/debug"
	"time"
)

const unknown = "unknown"

// Info contains build and version information.
type Info struct {
	Version      string `json:"version"`
	GitCommit    string `json:"gitCommit"`
	GitTreeState string `json:"gitTreeState"`
	BuildDate    string `json:"buildDate"`
	BuiltBy      string `json:"buildBy"`
	GoVersion    string `json:"goVersion"`
	Compiler     string `json:"compiler"`
	Platform     string `json:"platform"`
	Architecture string `json:"architecture"`
	Name         string `json:"name"`
	Description  string `json:"description"`
}

func (i *Info) String() string {
	return fmt.Sprintf("%s %s (%s)", i.Name, i.Version, i.GitCommit)
}

// Option allow customization of the Info struct.
type Option func(*Info)

func WithApplicationDetails(name, description string) Option {
	return func(info *Info) {
		info.Name = name
		info.Description = description
	}
}

func WithApplicationVersion(version, commit, treeState string) Option {
	return func(info *Info) {
		info.Version = version
		info.GitCommit = commit
		info.GitTreeState = treeState
	}
}

func WithBuildDetails(buildDate, builtBy string) Option {
	return func(info *Info) {
		info.BuildDate = buildDate
		info.BuiltBy = builtBy
	}
}

func WithPlatformArchitecture(platform, architecture string) Option {
	return func(info *Info) {
		info.Platform = platform
		info.Architecture = architecture
	}
}

func GetVersionInfo(opts ...Option) *Info {
	info := &Info{
		Version:      unknown,
		GitCommit:    unknown,
		GitTreeState: unknown,
		BuildDate:    unknown,
		BuiltBy:      unknown,
		GoVersion:    runtime.Version(),
		Compiler:     runtime.Compiler,
		Platform:     runtime.GOOS,
		Architecture: runtime.GOARCH,
	}
	buildInfo, ok := debug.ReadBuildInfo()
	if ok {
		info.GitCommit = cmp.Or(getKey(buildInfo, "vcs.revision"), unknown)
		info.GitTreeState = cmp.Or(getDirty(buildInfo), unknown)
		info.BuildDate = cmp.Or(getBuildDate(buildInfo), unknown)
	}
	for _, opt := range opts {
		opt(info)
	}
	return info
}

func getDirty(bi *debug.BuildInfo) string {
	modified := getKey(bi, "vcs.modified")
	if modified == "true" {
		return "dirty"
	}
	if modified == "false" {
		return "clean"
	}
	return ""
}

func getBuildDate(bi *debug.BuildInfo) string {
	buildTime := getKey(bi, "vcs.time")
	t, err := time.Parse("2006-01-02T15:04:05Z", buildTime)
	if err != nil {
		return ""
	}
	return t.Format("2006-01-02T15:04:05")
}

func getKey(info *debug.BuildInfo, key string) string {
	if info == nil {
		return ""
	}
	for _, setting := range info.Settings {
		if setting.Key == key {
			return setting.Value
		}
	}
	return ""
}
