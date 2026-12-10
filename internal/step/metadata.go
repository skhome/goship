package step

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/spf13/afero"

	"github.com/skhome/goship/api/plugin/protocol"
	"github.com/skhome/goship/internal/cli"
)

// ensure constructor implements [ProviderFunc].
var _ ProviderFunc = NewMetadataStep

// MetadataFileName is the name of the metadata file that is written into the distribution directory.
const MetadataFileName = "metadata.json"

// MetadataFile describes the build-relevant information captured in the metadata file.
// Its shape is deliberately independent of the template model: fields may be added or
// removed here without affecting the data made available to templated strings.
type MetadataFile struct {
	// ProjectName is the name of the project being built.
	ProjectName string `json:"projectName"`
	// Version is the current version of the project, if one could be detected.
	Version string `json:"version,omitempty"`
	// Branch is the current branch, if HEAD points to a branch.
	Branch string `json:"branch,omitempty"`
	// Tag is the current tag, if HEAD points to a tag.
	Tag string `json:"tag,omitempty"`
	// Commit is the full revision identifier of the build.
	Commit string `json:"commit,omitempty"`
	// Dirty indicates whether the working tree has uncommitted changes.
	Dirty bool `json:"dirty,omitempty"`
	// DateAt is the timestamp of the release in RFC3339 format.
	Date string `json:"date"`
}

// MetadataStep writes a metadata file describing the build into the distribution directory.
type MetadataStep struct {
	log      *slog.Logger
	fs       afero.Fs
	snapshot bool
	context  *PipelineContext
}

// NewMetadataStep implements [ProviderFunc].
func NewMetadataStep(settings *cli.EnvSettings, _ []any, pipelineContext *PipelineContext) Step {
	return &MetadataStep{
		log:      settings.Logger(),
		fs:       settings.Fs,
		snapshot: settings.Snapshot,
		context:  pipelineContext,
	}
}

// Execute writes the metadata file describing the build into the distribution directory.
func (s *MetadataStep) Execute(ctx context.Context) error {
	// check if the context has been canceled or timed out before proceeding
	if err := ctx.Err(); err != nil {
		return err
	}

	s.log.InfoContext(ctx, "collecting metadata")

	meta := s.collect()

	data, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("failed to encode metadata: %w", err)
	}
	data = append(data, '\n')

	path := filepath.Join(s.context.DistDir, MetadataFileName)
	if err := afero.WriteFile(s.fs, path, data, 0o644); err != nil {
		return fmt.Errorf("failed to write metadata file %q: %w", path, err)
	}

	s.context.Artifacts = append(s.context.Artifacts, protocol.Artifact{
		Name: MetadataFileName,
		Path: path,
		Type: protocol.ArtifactTypeMetadata,
	})

	s.log.InfoContext(ctx, "metadata written", slog.String("file", path))
	return nil
}

// collect assembles the metadata file from the run settings and the pipeline data.
func (s *MetadataStep) collect() MetadataFile {
	meta := MetadataFile{
		ProjectName: s.context.ProjectName,
		Date:        s.context.StartedAt.UTC().Format(time.RFC3339),
	}

	version := s.context.Version
	if version == nil {
		return meta
	}

	meta.Version = version.CurrentVersion
	meta.Branch = version.Branch
	meta.Tag = version.Tag
	meta.Commit = version.Commit
	meta.Dirty = version.Dirty

	return meta
}
