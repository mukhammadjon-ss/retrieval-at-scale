//go:build integration

package jobs

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// The invariant the whole Phase 2 pipeline depends on:
//
//	workers crash at random, leases expire, jobs are reclaimed, yet every job
//	ends up done, and an idempotent side effect is applied exactly once.
//
// "Crash" = a worker abandons a claimed job without Complete/Fail/Release,
// as a SIGKILLed process would. The real kill -9 test against the pipeline
// is its own issue; this one proves the library underneath.
func TestChaosEveryJobDoneEffectsExactlyOnce(t *testing.T) {
	db := testDB(t)
	// 20% crash rate: allow plenty of attempts so no job is parked as failed.
	q := New(db, Options{DefaultMaxAttempts: 50, BackoffBase: 10 * time.Millisecond, BackoffMax: 50 * time.Millisecond})
	ctx := context.Background()
	const jobs, workers = 500, 8
	enqueueN(t, q, "embed", jobs)

	// Side-effect table with a unique key, like an upsert keyed by passage ID.
	if _, err := db.ExecContext(ctx, `CREATE TABLE effects (job_id bigint PRIMARY KEY, n int NOT NULL DEFAULT 1)`); err != nil {
		t.Fatal(err)
	}

	var crashes, handled atomic.Int64
	var wg sync.WaitGroup
	deadline := time.Now().Add(30 * time.Second)
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rng := rand.New(rand.NewSource(int64(w)))
			name := fmt.Sprintf("w%d", w)
			for time.Now().Before(deadline) {
				got, err := q.Claim(ctx, "embed", name, 5, 300*time.Millisecond)
				if err != nil {
					t.Error(err)
					return
				}
				if len(got) == 0 {
					st, _ := q.Stats(ctx, "embed")
					if st[StatusDone] == jobs {
						return
					}
					time.Sleep(50 * time.Millisecond)
					continue
				}
				for _, j := range got {
					switch r := rng.Float64(); {
					case r < 0.10: // crash before the side effect
						crashes.Add(1)
						continue
					case r < 0.20: // crash after the side effect, before Complete
						applyEffect(t, q, j)
						crashes.Add(1)
						continue
					}
					applyEffect(t, q, j)
					handled.Add(1)
					if err := q.Complete(ctx, j); err != nil && !errors.Is(err, ErrLostLease) {
						t.Error(err)
					}
				}
			}
		}()
	}
	wg.Wait()

	if got := statusCount(t, q, "embed", StatusDone); got != jobs {
		t.Fatalf("%d/%d jobs done after chaos (%d crashes)", got, jobs, crashes.Load())
	}
	var rows, multi int
	db.QueryRowContext(ctx, `SELECT count(*), count(*) FILTER (WHERE n > 1) FROM effects`).Scan(&rows, &multi)
	if rows != jobs {
		t.Fatalf("effects rows = %d, want %d", rows, jobs)
	}
	t.Logf("%d crashes injected; %d effects were re-applied idempotently", crashes.Load(), multi)
}

// applyEffect is idempotent: re-running it for the same job only bumps a
// counter on the existing row instead of creating a duplicate.
func applyEffect(t *testing.T, q *Queue, j Job) {
	t.Helper()
	if _, err := q.db.ExecContext(context.Background(),
		`INSERT INTO effects (job_id) VALUES ($1) ON CONFLICT (job_id) DO UPDATE SET n = effects.n + 1`, j.ID); err != nil {
		t.Error(err)
	}
}
