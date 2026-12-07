package jobs

import (
	"context"
	"errors"
	"time"
)

// Handler processes one job. Returning nil completes it; returning an error
// fails it (retried unless Permanent). The ctx is cancelled when the worker
// gives up on the job (lease lost, or shutdown drain timed out); handlers that
// call external services must pass it along.
type Handler func(ctx context.Context, j Job) error

// WorkerConfig configures Run. Zero durations mean the defaults below.
type WorkerConfig struct {
	Queue       string // required
	WorkerID    string // required; unique per process, e.g. hostname-pid
	Concurrency int    // max jobs in flight in this process; default 4

	Lease          time.Duration // default 30s
	HeartbeatEvery time.Duration // default Lease/3; must be < Lease
	PollInterval   time.Duration // sleep after an empty Claim; default 500ms

	// DrainTimeout is how long Run waits for in-flight jobs after ctx is
	// cancelled before it cancels their contexts and Releases them.
	// Keep it below the container's stop timeout (ECS stopTimeout / k8s
	// terminationGracePeriodSeconds). Default 10s.
	DrainTimeout time.Duration
}

// Run claims and processes jobs from cfg.Queue until ctx is cancelled, then
// shuts down gracefully and returns nil. It returns an error only for invalid
// config or if it cannot reach the database at startup.
//
// Required behaviour (worker_test.go):
//
//  1. Never more than cfg.Concurrency handlers running at once; claim only as
//     many jobs as there are free slots.
//  2. Heartbeat every running job every HeartbeatEvery. If a heartbeat
//     returns ErrLostLease, cancel that handler's ctx and do not Complete/Fail.
//  3. Handler returns nil → Complete; error → Fail(err). A panic in a handler
//     is recovered and treated as an error.
//  4. On ctx cancel: stop claiming immediately; wait up to DrainTimeout for
//     in-flight handlers; then cancel the rest and Release them (attempt not
//     consumed). Return after every job is completed, failed or released.
//
// TODO(Phase 2: "Worker runtime: concurrency, heartbeats, graceful shutdown"): implement.
func (q *Queue) Run(ctx context.Context, cfg WorkerConfig, h Handler) error {
	return errors.New("jobs: Run not implemented")
}
