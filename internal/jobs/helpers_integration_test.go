//go:build integration

package jobs

import (
	"context"
	"database/sql"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
)

// Integration tests: `make test-jobs` (starts Postgres via docker compose).
// Each test gets its own Postgres schema, so tests can run in parallel and
// never see each other's jobs.

const envDSN = "JOBS_TEST_DSN" // e.g. postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable

// fastOpts keeps retry delays tiny so retry tests finish quickly.
var fastOpts = Options{DefaultMaxAttempts: 5, BackoffBase: 10 * time.Millisecond, BackoffMax: 50 * time.Millisecond}

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := os.Getenv(envDSN)
	if dsn == "" {
		t.Skipf("%s not set; run `make test-jobs`", envDSN)
	}
	ctx := context.Background()

	admin, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { admin.Close() })

	schema := fmt.Sprintf("jobs_test_%d_%d", time.Now().UnixNano(), rand.Intn(1_000_000))
	if _, err := admin.ExecContext(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() { admin.ExecContext(context.Background(), "DROP SCHEMA "+schema+" CASCADE") })

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse %s: %v", envDSN, err)
	}
	qs := u.Query()
	qs.Set("search_path", schema)
	u.RawQuery = qs.Encode()

	db, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	db.SetMaxOpenConns(40)
	t.Cleanup(func() { db.Close() })

	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if err := Migrate(ctx, db); err != nil {
		t.Fatalf("Migrate must be idempotent; second run: %v", err)
	}
	return db
}

func testQueue(t *testing.T) *Queue {
	t.Helper()
	return New(testDB(t), fastOpts)
}

func mustEnqueue(t *testing.T, q *Queue, p EnqueueParams) int64 {
	t.Helper()
	id, _, err := q.Enqueue(context.Background(), p)
	if err != nil {
		t.Fatalf("Enqueue(%s): %v", p.DedupeKey, err)
	}
	return id
}

func enqueueN(t *testing.T, q *Queue, queue string, n int) []int64 {
	t.Helper()
	ids := make([]int64, n)
	for i := range n {
		ids[i] = mustEnqueue(t, q, EnqueueParams{Queue: queue, DedupeKey: fmt.Sprintf("%s:%d", queue, i), Payload: map[string]int{"i": i}})
	}
	return ids
}

func mustGet(t *testing.T, q *Queue, id int64) Job {
	t.Helper()
	j, err := q.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get(%d): %v", id, err)
	}
	return j
}

func mustClaimOne(t *testing.T, q *Queue, queue, worker string, lease time.Duration) Job {
	t.Helper()
	got, err := q.Claim(context.Background(), queue, worker, 1, lease)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("Claim returned %d jobs, want 1", len(got))
	}
	return got[0]
}

// eventually polls cond until it is true or the timeout passes.
func eventually(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out after %v waiting for: %s", timeout, what)
}

func statusCount(t *testing.T, q *Queue, queue string, s Status) int {
	t.Helper()
	st, err := q.Stats(context.Background(), queue)
	if err != nil {
		t.Fatalf("Stats: %v", err)
	}
	return st[s]
}
