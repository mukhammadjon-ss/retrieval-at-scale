// Package jobs is a Postgres-backed job queue: the coordination layer for the
// Phase 2 ingestion pipeline. Many worker processes (replicas) share one
// Postgres primary; the database is the only place they coordinate.
//
// Guarantees the package must provide (each one is pinned by tests):
//
//   - Enqueue is idempotent per DedupeKey, even when many replicas enqueue the
//     same key at the same moment (unique constraint + ON CONFLICT).
//   - A job is held by at most one worker at a time: Claim uses
//     FOR UPDATE SKIP LOCKED and gives the worker a lease.
//   - A worker that dies simply stops renewing its lease; once the lease
//     expires, another worker can claim the job again (attempt + 1).
//   - Fencing: Complete, Fail, Heartbeat and Release only succeed if the caller
//     still owns the attempt it claimed. A zombie worker whose lease expired
//     gets ErrLostLease and changes nothing.
//   - Failures retry with exponential backoff and jitter; after MaxAttempts,
//     or on a Permanent error, the job is parked as StatusFailed (the DLQ).
//
// Delivery is at-least-once. Handlers must be idempotent.
//
// Spec: jobs_test.go, worker_test.go and chaos_test.go (build tag
// "integration", need Postgres: `make test-jobs`) and backoff_test.go (no DB).
// Implement until they all pass. Issues: see issues/backlog.md, Phase 2.
package jobs

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"time"
)

// Status is the lifecycle state of a job.
//
//	pending ──Claim──▶ running ──Complete──▶ done
//	   ▲                  │
//	   └──Fail (retry)────┤
//	   └──Release─────────┤
//	                      └──Fail (exhausted / Permanent)──▶ failed
//
// A running job whose lease expired is claimable again, exactly like pending.
type Status string

const (
	StatusPending Status = "pending"
	StatusRunning Status = "running"
	StatusDone    Status = "done"
	StatusFailed  Status = "failed"
)

// ErrLostLease is returned when the caller no longer owns the job attempt it
// is acting on (its lease expired and the job was reclaimed, or it was
// already completed/failed/released).
var ErrLostLease = errors.New("jobs: lease lost")

// ErrNotFound is returned by Get for an unknown job ID.
var ErrNotFound = errors.New("jobs: not found")

// Job is one row of the jobs table as seen by a worker.
type Job struct {
	ID          int64
	Queue       string
	DedupeKey   string
	Payload     json.RawMessage
	Status      Status
	RunAt       time.Time
	Attempt     int // 0 before the first claim; each Claim increments it
	MaxAttempts int
	LockedBy    string     // worker ID holding the lease ("" when not running)
	LeaseUntil  *time.Time // nil when not running
	LastError   string
}

// EnqueueParams describes a job to create.
type EnqueueParams struct {
	Queue string // required
	// DedupeKey makes Enqueue idempotent: a second Enqueue with the same key
	// returns the existing job's ID and created=false. Required.
	DedupeKey   string
	Payload     any       // marshalled with encoding/json; nil → {}
	RunAt       time.Time // zero → now
	MaxAttempts int       // <= 0 → Options.DefaultMaxAttempts
}

// Options configure a Queue. Zero values mean the defaults below.
type Options struct {
	DefaultMaxAttempts int           // default 5
	BackoffBase        time.Duration // default 1s; delay after attempt n ≈ base * 2^(n-1)
	BackoffMax         time.Duration // default 10m; cap before jitter
}

// Queue is safe for concurrent use by many goroutines and many processes.
type Queue struct {
	db   *sql.DB
	opts Options
}

// New returns a Queue using db. It does not create the schema; call Migrate.
func New(db *sql.DB, opts Options) *Queue {
	if opts.DefaultMaxAttempts <= 0 {
		opts.DefaultMaxAttempts = 5
	}
	if opts.BackoffBase <= 0 {
		opts.BackoffBase = time.Second
	}
	if opts.BackoffMax <= 0 {
		opts.BackoffMax = 10 * time.Minute
	}
	return &Queue{db: db, opts: opts}
}

//go:embed schema.sql
var schemaSQL string

// Migrate creates the schema (tables, indexes) idempotently. Table names are
// unqualified, so the connection's search_path decides where they live (tests
// rely on this to isolate each test in its own schema).
func Migrate(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, schemaSQL)
	return err
}

// Enqueue creates a job unless one with the same DedupeKey already exists.
// It returns the job's ID and whether this call created it.
//
// TODO(Phase 2: "Job queue: schema + idempotent enqueue"): implement.
func (q *Queue) Enqueue(ctx context.Context, p EnqueueParams) (id int64, created bool, err error) {
	return 0, false, errors.New("jobs: Enqueue not implemented")
}

// EnqueueTx is Enqueue inside the caller's transaction, so a job can be created
// atomically with the business write that needs it (a free outbox): if the
// transaction rolls back, the job never existed.
//
// TODO(Phase 2: "Job queue: schema + idempotent enqueue"): implement.
func (q *Queue) EnqueueTx(ctx context.Context, tx *sql.Tx, p EnqueueParams) (id int64, created bool, err error) {
	return 0, false, errors.New("jobs: EnqueueTx not implemented")
}

// Get returns one job by ID, or ErrNotFound. Used for inspection and tests.
//
// TODO(Phase 2: "Job queue: schema + idempotent enqueue"): implement.
func (q *Queue) Get(ctx context.Context, id int64) (Job, error) {
	return Job{}, errors.New("jobs: Get not implemented")
}

// Claim atomically takes up to limit claimable jobs from queue for workerID,
// oldest RunAt first (ties broken by ID). A job is claimable when it is pending with RunAt <= now,
// or running with an expired lease, and Attempt < MaxAttempts. Claimed jobs
// become running, Attempt+1, LockedBy=workerID, LeaseUntil=now+lease.
// Concurrent callers never receive the same job (FOR UPDATE SKIP LOCKED).
// Returns an empty slice, not an error, when nothing is claimable.
//
// TODO(Phase 2: "Job queue: claim with SKIP LOCKED + leases"): implement.
func (q *Queue) Claim(ctx context.Context, queue, workerID string, limit int, lease time.Duration) ([]Job, error) {
	return nil, errors.New("jobs: Claim not implemented")
}

// Complete marks j done. It succeeds only if j is still running under the same
// Attempt (fencing); otherwise it returns ErrLostLease and changes nothing.
//
// TODO(Phase 2: "Job queue: complete/fail with fencing, retries, dead-letter"): implement.
func (q *Queue) Complete(ctx context.Context, j Job) error {
	return errors.New("jobs: Complete not implemented")
}

// Fail records cause on j. If j has attempts left and cause is not Permanent,
// j goes back to pending with RunAt = now + Backoff(...); otherwise it becomes
// failed. The lease is cleared either way. Same fencing rule as Complete.
//
// TODO(Phase 2: "Job queue: complete/fail with fencing, retries, dead-letter"): implement.
func (q *Queue) Fail(ctx context.Context, j Job, cause error) error {
	return errors.New("jobs: Fail not implemented")
}

// Release gives j back without counting the attempt: pending, RunAt = now,
// Attempt - 1, lease cleared. Used on graceful shutdown: being stopped by a
// deploy is not a failure. Same fencing rule as Complete.
//
// TODO(Phase 2: "Worker runtime: concurrency, heartbeats, graceful shutdown"): implement.
func (q *Queue) Release(ctx context.Context, j Job) error {
	return errors.New("jobs: Release not implemented")
}

// Heartbeat extends j's lease to now+lease. Same fencing rule as Complete.
//
// TODO(Phase 2: "Worker runtime: concurrency, heartbeats, graceful shutdown"): implement.
func (q *Queue) Heartbeat(ctx context.Context, j Job, lease time.Duration) error {
	return errors.New("jobs: Heartbeat not implemented")
}

// ReapExhausted moves jobs that are running with an expired lease and no
// attempts left (the worker died on the last attempt) to failed, with
// LastError explaining why. Returns how many it moved.
//
// TODO(Phase 2: "Job queue: complete/fail with fencing, retries, dead-letter"): implement.
func (q *Queue) ReapExhausted(ctx context.Context) (int, error) {
	return 0, errors.New("jobs: ReapExhausted not implemented")
}

// Stats counts jobs in queue by status. Statuses with no jobs may be omitted.
//
// TODO(Phase 2: "Job queue: schema + idempotent enqueue"): implement.
func (q *Queue) Stats(ctx context.Context, queue string) (map[Status]int, error) {
	return nil, errors.New("jobs: Stats not implemented")
}

// permanentError marks an error that retrying cannot fix (a poisoned batch,
// invalid input). Fail parks such jobs as failed immediately.
type permanentError struct{ err error }

func (e permanentError) Error() string { return e.err.Error() }
func (e permanentError) Unwrap() error { return e.err }

// Permanent wraps err so that Fail does not retry it.
func Permanent(err error) error { return permanentError{err: err} }

// IsPermanent reports whether err (or anything it wraps) came from Permanent.
func IsPermanent(err error) bool {
	var p permanentError
	return errors.As(err, &p)
}

// Backoff returns the retry delay after the given attempt (1-based):
//
//	d = min(base * 2^(attempt-1), max) * (0.5 + jitter)
//
// where jitter is in [0, 1). Jitter spreads retries so that a burst of
// failures does not come back as a synchronized burst. attempt < 1 is treated
// as 1. The doubling must not overflow for large attempts.
//
// TODO(Phase 2: "Job queue: complete/fail with fencing, retries, dead-letter"): implement.
func Backoff(attempt int, base, max time.Duration, jitter float64) time.Duration {
	return 0
}
