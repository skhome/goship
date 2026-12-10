package step

import (
	"github.com/skhome/goship/api/plugin/protocol"
)

// PipelineContext carries data produced by pipeline steps for consumption by later steps.
type PipelineContext struct {
	// DistDir is the resolved, validated, absolute path to the distribution directory,
	// set by the DistCheckStep once it has confirmed the directory exists and is usable.
	DistDir string
	// Parallelism is the maximum number of parallel workers to use (e.g. for building artifacts).
	Parallelism int
	// Version is the consolidated version data set by the DetectVersionStep.
	Version *protocol.VersionData
	// TemplateModel contains the data available to templated strings in the configuration.
	// The pipeline seeds it with the run-wide values (project name, snapshot flag,
	// run time); each step fills in its own contributions as the pipeline progresses.
	TemplateModel protocol.TemplateModel
}

// NewPipelineContext creates an empty pipeline context.
func NewPipelineContext() *PipelineContext {
	return &PipelineContext{}
}
