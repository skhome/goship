package golang

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/skhome/goship/api/plugin/protocol"
)

type Logger interface {
	Error(ctx context.Context, message string, attrs ...slog.Attr)
	Warn(ctx context.Context, message string, attrs ...slog.Attr)
	Info(ctx context.Context, message string, attrs ...slog.Attr)
	Debug(ctx context.Context, message string, attrs ...slog.Attr)
}

// JobExecutorPool executes build jobs in parallel using a fixed pool of
// worker goroutines that consume jobs from a shared, buffered queue.
type JobExecutorPool struct {
	workers int
	run     runFunc
	log     Logger
}

// NewJobExecutorPool creates a new executor pool with the given number of
// workers. A non-positive worker count falls back to a CPU-derived default
// (runtime.NumCPU()/4 with a minimum of 1). The run function is invoked once
// per job with the job's prepared command.
func NewJobExecutorPool(workers int, run runFunc, log Logger) *JobExecutorPool {
	if workers <= 0 {
		workers = max(runtime.NumCPU()/4, 1)
	}
	return &JobExecutorPool{
		workers: workers,
		run:     run,
		log:     log,
	}
}

// Execute runs all jobs in parallel and returns the artifacts of every
// successfully executed job along with the errors joined from every failed job.
// All jobs are executed regardless of sibling failures; errors are aggregated
// rather than fail-fast. The pool never mutates the jobs or their commands, but
// it populates each job's Stdout/Stderr buffers while running it.
func (p *JobExecutorPool) Execute(ctx context.Context, jobs []BuildJob) ([]protocol.Artifact, error) {
	if len(jobs) == 0 {
		return nil, nil
	}

	workers := min(p.workers, len(jobs))
	jobQueue := make(chan BuildJob, len(jobs))

	var (
		mu        sync.Mutex
		errs      []error
		artifacts []protocol.Artifact
	)
	collect := func(err error) {
		mu.Lock()
		errs = append(errs, err)
		mu.Unlock()
	}
	collectArtifact := func(artifact protocol.Artifact) {
		mu.Lock()
		artifacts = append(artifacts, artifact)
		mu.Unlock()
	}

	group := new(errgroup.Group)
	group.Go(func() error {
		defer close(jobQueue)
		for i := range jobs {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case jobQueue <- jobs[i]:
			}
		}
		return nil
	})

	for range workers {
		group.Go(func() error {
			for job := range jobQueue {
				p.log.Info(
					ctx,
					"building",
					slog.String("name", job.Artifact.Name),
					slog.String("path", jobDirPath(job)),
					slog.String("goos", job.Target.Goos),
					slog.String("goarch", job.Target.Goarch),
				)
				if err := p.run(job.Cmd); err != nil {
					collect(err)
					continue
				}
				collectArtifact(job.Artifact)
			}
			return nil
		})
	}

	if err := group.Wait(); err != nil {
		collect(err)
	}
	return artifacts, errors.Join(errs...)
}

// jobDirPath returns the job's command working directory as a path relative
// to the job's workspace. When the command directory is not inside the
// workspace, the absolute path is returned unchanged.
func jobDirPath(job BuildJob) string {
	if job.Cmd == nil {
		return ""
	}
	rel, err := filepath.Rel(job.Workspace, job.Cmd.Dir)
	if err != nil {
		return job.Cmd.Dir
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return job.Cmd.Dir
	}
	return rel
}
