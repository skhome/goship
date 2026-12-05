package golang

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"os/exec"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/skhome/goship/api/plugin/protocol"
)

var (
	errJobA = errors.New("job a failed")
	errJobC = errors.New("job c failed")

	noopRun = func(_ *exec.Cmd) error { return nil }
)

type TestDoubleLogger struct {
	messages []protocol.LogParams
	mu       sync.Mutex
}

func (l *TestDoubleLogger) Log(_ context.Context, level protocol.LogLevel, message string, attrs ...slog.Attr) {
	l.mu.Lock()
	defer l.mu.Unlock()
	params := protocol.LogParams{
		Level:   level,
		Message: message,
		Attrs:   make(map[string]any, len(attrs)),
	}
	for _, attr := range attrs {
		params.Attrs[attr.Key] = attr
	}
	l.messages = append(l.messages, params)
}

func (l *TestDoubleLogger) Error(_ context.Context, message string, attrs ...slog.Attr) {
	l.Log(context.Background(), protocol.LogLevelError, message, attrs...)
}

func (l *TestDoubleLogger) Warn(_ context.Context, message string, attrs ...slog.Attr) {
	l.Log(context.Background(), protocol.LogLevelWarn, message, attrs...)
}

func (l *TestDoubleLogger) Info(_ context.Context, message string, attrs ...slog.Attr) {
	l.Log(context.Background(), protocol.LogLevelInfo, message, attrs...)
}

func (l *TestDoubleLogger) Debug(_ context.Context, message string, attrs ...slog.Attr) {
	l.Log(context.Background(), protocol.LogLevelDebug, message, attrs...)
}

func TestJobExecutorPool(t *testing.T) {
	t.Parallel()

	fakeJob := func(name string) BuildJob {
		return BuildJob{
			Cmd:      exec.Command("echo", name),
			Artifact: protocol.Artifact{Name: name},
		}
	}

	type poolState struct {
		mu       sync.Mutex
		executed []string
		live     atomic.Int64
		peak     atomic.Int64
	}

	captureJob := func() BuildJob {
		job := BuildJob{
			Cmd:    exec.Command("sh", "-c", "echo out; echo err >&2"),
			Stdout: new(bytes.Buffer),
			Stderr: new(bytes.Buffer),
		}
		job.Cmd.Stdout, job.Cmd.Stderr = job.Stdout, job.Stderr
		return job
	}

	capture := captureJob()
	tests := []struct {
		name           string
		workers        int
		jobs           []BuildJob
		setup          func(t *testing.T, pool *JobExecutorPool, state *poolState)
		check          func(t *testing.T, err error, state *poolState)
		checkArtifacts func(t *testing.T, artifacts []protocol.Artifact)
	}{
		{
			name:    "stdout and stderr are captured into the job buffers",
			workers: 2,
			jobs:    []BuildJob{capture},
			setup: func(_ *testing.T, pool *JobExecutorPool, _ *poolState) {
				pool.run = func(cmd *exec.Cmd) error { return cmd.Run() }
			},
			check: func(t *testing.T, err error, _ *poolState) {
				require.NoError(t, err)
				assert.Equal(t, "out\n", capture.Stdout.String())
				assert.Equal(t, "err\n", capture.Stderr.String())
			},
		},
		{
			name:    "all jobs are executed",
			workers: 4,
			jobs:    []BuildJob{fakeJob("a"), fakeJob("b"), fakeJob("c"), fakeJob("d")},
			setup: func(_ *testing.T, pool *JobExecutorPool, state *poolState) {
				pool.run = func(cmd *exec.Cmd) error {
					state.mu.Lock()
					state.executed = append(state.executed, cmd.Args[1])
					state.mu.Unlock()
					return nil
				}
			},
			check: func(t *testing.T, err error, state *poolState) {
				require.NoError(t, err)
				assert.ElementsMatch(t, []string{"a", "b", "c", "d"}, state.executed)
			},
		},
		{
			name:    "job errors are joined",
			workers: 2,
			jobs:    []BuildJob{fakeJob("a"), fakeJob("b"), fakeJob("c")},
			setup: func(_ *testing.T, pool *JobExecutorPool, _ *poolState) {
				pool.run = func(cmd *exec.Cmd) error {
					switch cmd.Args[1] {
					case "a":
						return errJobA
					case "c":
						return errJobC
					}
					return nil
				}
			},
			check: func(t *testing.T, err error, _ *poolState) {
				require.Error(t, err)
				require.ErrorIs(t, err, errJobA)
				require.ErrorIs(t, err, errJobC)
			},
		},
		{
			name:    "only artifacts of successful jobs are returned",
			workers: 2,
			jobs:    []BuildJob{fakeJob("a"), fakeJob("b"), fakeJob("c")},
			setup: func(_ *testing.T, pool *JobExecutorPool, _ *poolState) {
				pool.run = func(cmd *exec.Cmd) error {
					if cmd.Args[1] == "b" {
						return errJobA
					}
					return nil
				}
			},
			check: func(t *testing.T, err error, _ *poolState) {
				require.ErrorIs(t, err, errJobA)
			},
			checkArtifacts: func(t *testing.T, artifacts []protocol.Artifact) {
				require.Len(t, artifacts, 2)
				assert.ElementsMatch(t, []string{"a", "c"}, []string{artifacts[0].Name, artifacts[1].Name})
			},
		},
		{
			name:    "empty job list is a no-op",
			workers: 4,
			jobs:    nil,
			setup:   func(_ *testing.T, _ *JobExecutorPool, _ *poolState) {},
			check: func(t *testing.T, err error, state *poolState) {
				require.NoError(t, err)
				assert.Empty(t, state.executed)
			},
		},
		{
			name:    "concurrency never exceeds the worker count",
			workers: 2,
			jobs:    []BuildJob{fakeJob("a"), fakeJob("b"), fakeJob("c"), fakeJob("d"), fakeJob("e"), fakeJob("f")},
			setup: func(_ *testing.T, pool *JobExecutorPool, state *poolState) {
				pool.run = func(_ *exec.Cmd) error {
					cur := state.live.Add(1)
					for {
						old := state.peak.Load()
						if cur <= old || state.peak.CompareAndSwap(old, cur) {
							break
						}
					}
					time.Sleep(time.Millisecond)
					state.live.Add(-1)
					return nil
				}
			},
			check: func(t *testing.T, err error, state *poolState) {
				require.NoError(t, err)
				assert.LessOrEqual(t, state.peak.Load(), int64(2))
				assert.Greater(t, state.peak.Load(), int64(1), "jobs should actually run concurrently")
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			state := &poolState{}
			logger := &TestDoubleLogger{}
			pool := NewJobExecutorPool(tt.workers, noopRun, logger)
			if tt.setup != nil {
				tt.setup(t, pool, state)
			}
			artifacts, err := pool.Execute(t.Context(), tt.jobs)
			tt.check(t, err, state)
			if tt.checkArtifacts != nil {
				tt.checkArtifacts(t, artifacts)
			}
		})
	}
}

func TestJobExecutorPoolDefaultWorkers(t *testing.T) {
	t.Parallel()

	pool := NewJobExecutorPool(0, noopRun, &TestDoubleLogger{})
	assert.Equal(t, max(runtime.NumCPU()/4, 1), pool.workers)
}

func TestJobDirPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		workspace string
		cmdDir    string
		want      string
	}{
		{name: "child directory is relativized", workspace: "/workspace", cmdDir: "/workspace/cmd/app", want: "cmd/app"},
		{name: "workspace root logs as dot", workspace: "/workspace", cmdDir: "/workspace", want: "."},
		{name: "outside directory stays absolute", workspace: "/workspace", cmdDir: "/other/place", want: "/other/place"},
		{name: "sibling prefix directory stays absolute", workspace: "/workspace", cmdDir: "/workspace2", want: "/workspace2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			job := BuildJob{Workspace: tt.workspace, Cmd: exec.Command("go")}
			job.Cmd.Dir = tt.cmdDir
			assert.Equal(t, tt.want, jobDirPath(job))
		})
	}
}
