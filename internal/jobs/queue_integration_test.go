//go:build integration

package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

// ---------- Issue: schema + idempotent enqueue ----------

func TestEnqueueAndGet(t *testing.T) {
	q := testQueue(t)
	id, created, err := q.Enqueue(context.Background(), EnqueueParams{
		Queue: "embed", DedupeKey: "run1:0-1000", Payload: map[string]int{"start": 0, "end": 1000},
	})
	if err != nil || !created || id == 0 {
		t.Fatalf("Enqueue = (%d, %v, %v), want (id>0, true, nil)", id, created, err)
	}
	j := mustGet(t, q, id)
	if j.Status != StatusPending || j.Attempt != 0 || j.MaxAttempts != fastOpts.DefaultMaxAttempts {
		t.Fatalf("new job = status %q attempt %d max %d; want pending, 0, %d",
			j.Status, j.Attempt, j.MaxAttempts, fastOpts.DefaultMaxAttempts)
	}
	var p map[string]int
	if err := json.Unmarshal(j.Payload, &p); err != nil || p["end"] != 1000 {
		t.Fatalf("payload round-trip = %s (%v)", j.Payload, err)
	}
	if j.LeaseUntil != nil || j.LockedBy != "" {
		t.Fatal("pending job must have no lease and no owner")
	}
}

func TestGetUnknownIsErrNotFound(t *testing.T) {
	q := testQueue(t)
	if _, err := q.Get(context.Background(), 987654); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get(unknown) err = %v, want ErrNotFound", err)
	}
}

func TestEnqueueDedupe(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	p := EnqueueParams{Queue: "embed", DedupeKey: "same"}
	id1, c1, err1 := q.Enqueue(ctx, p)
	id2, c2, err2 := q.Enqueue(ctx, p)
	if err1 != nil || err2 != nil {
		t.Fatalf("errors: %v, %v", err1, err2)
	}
	if !c1 || c2 || id1 != id2 {
		t.Fatalf("got (%d,%v) then (%d,%v); want same id, created only first time", id1, c1, id2, c2)
	}
}

// Race #1: every scheduler replica fires the same tick at the same moment.
func TestEnqueueConcurrentDedupe(t *testing.T) {
	q := testQueue(t)
	const n = 30
	var wg sync.WaitGroup
	ids := make([]int64, n)
	created := make([]bool, n)
	errs := make([]error, n)
	start := make(chan struct{})
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			ids[i], created[i], errs[i] = q.Enqueue(context.Background(), EnqueueParams{Queue: "embed", DedupeKey: "tick:12:00"})
		}()
	}
	close(start)
	wg.Wait()

	creators := 0
	for i := range n {
		if errs[i] != nil {
			t.Fatalf("replica %d: %v (a duplicate must not be an error)", i, errs[i])
		}
		if ids[i] != ids[0] {
			t.Fatalf("replica %d got id %d, replica 0 got %d", i, ids[i], ids[0])
		}
		if created[i] {
			creators++
		}
	}
	if creators != 1 {
		t.Fatalf("%d callers report created=true, want exactly 1", creators)
	}
	if got := statusCount(t, q, "embed", StatusPending); got != 1 {
		t.Fatalf("%d pending jobs, want 1", got)
	}
}

func TestEnqueueTxRollsBackWithTransaction(t *testing.T) {
	db := testDB(t)
	q := New(db, fastOpts)
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	id, _, err := q.EnqueueTx(ctx, tx, EnqueueParams{Queue: "embed", DedupeKey: "rolled-back"})
	if err != nil {
		t.Fatalf("EnqueueTx: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if _, err := q.Get(ctx, id); !errors.Is(err, ErrNotFound) {
		t.Fatalf("after rollback Get err = %v, want ErrNotFound", err)
	}

	tx, _ = db.BeginTx(ctx, nil)
	id, _, err = q.EnqueueTx(ctx, tx, EnqueueParams{Queue: "embed", DedupeKey: "committed"})
	if err != nil {
		t.Fatalf("EnqueueTx: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	mustGet(t, q, id)
}

func TestStatsCountsByStatus(t *testing.T) {
	q := testQueue(t)
	enqueueN(t, q, "embed", 3)
	enqueueN(t, q, "other", 2)
	mustClaimOne(t, q, "embed", "w1", time.Minute)

	st, err := q.Stats(context.Background(), "embed")
	if err != nil {
		t.Fatal(err)
	}
	if st[StatusPending] != 2 || st[StatusRunning] != 1 {
		t.Fatalf("Stats(embed) = %v, want pending:2 running:1 (other queue excluded)", st)
	}
}

// ---------- Issue: claim with SKIP LOCKED + leases ----------

func TestClaimSetsLeaseAndOwner(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	before := time.Now()
	j := mustClaimOne(t, q, "embed", "worker-1", 30*time.Second)

	if j.ID != id || j.Status != StatusRunning || j.Attempt != 1 || j.LockedBy != "worker-1" {
		t.Fatalf("claimed = %+v; want id %d running attempt 1 owner worker-1", j, id)
	}
	if j.LeaseUntil == nil {
		t.Fatal("claimed job has no lease")
	}
	if d := j.LeaseUntil.Sub(before); d < 25*time.Second || d > 40*time.Second {
		t.Fatalf("lease ends %v after claim, want ≈30s", d)
	}
	if got := mustGet(t, q, id); got.Status != StatusRunning || got.Attempt != 1 {
		t.Fatalf("stored job = %+v, want running attempt 1", got)
	}
}

func TestClaimEmptyQueueReturnsNoError(t *testing.T) {
	q := testQueue(t)
	got, err := q.Claim(context.Background(), "embed", "w", 10, time.Minute)
	if err != nil || len(got) != 0 {
		t.Fatalf("Claim(empty) = %d jobs, %v; want 0, nil", len(got), err)
	}
}

func TestClaimRespectsLimitAndOrder(t *testing.T) {
	q := testQueue(t)
	now := time.Now()
	late := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "late", RunAt: now.Add(-1 * time.Minute)})
	early := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "early", RunAt: now.Add(-3 * time.Minute)})
	mid := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "mid", RunAt: now.Add(-2 * time.Minute)})

	got, err := q.Claim(context.Background(), "embed", "w", 2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != early || got[1].ID != mid {
		t.Fatalf("claimed %v, want [%d %d] (oldest RunAt first, limit 2); %d stays", jobIDs(got), early, mid, late)
	}
}

func TestClaimSkipsFutureJobs(t *testing.T) {
	q := testQueue(t)
	mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "later", RunAt: time.Now().Add(time.Hour)})
	got, err := q.Claim(context.Background(), "embed", "w", 10, time.Minute)
	if err != nil || len(got) != 0 {
		t.Fatalf("claimed %d jobs (%v), want 0: RunAt is in the future", len(got), err)
	}
}

func TestClaimQueueIsolation(t *testing.T) {
	q := testQueue(t)
	enqueueN(t, q, "bm25", 3)
	got, err := q.Claim(context.Background(), "embed", "w", 10, time.Minute)
	if err != nil || len(got) != 0 {
		t.Fatalf("Claim(embed) took %d jobs from another queue (%v)", len(got), err)
	}
}

func TestClaimDoesNotTakeLeasedJob(t *testing.T) {
	q := testQueue(t)
	mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	mustClaimOne(t, q, "embed", "w1", time.Minute)
	got, err := q.Claim(context.Background(), "embed", "w2", 10, time.Minute)
	if err != nil || len(got) != 0 {
		t.Fatalf("w2 claimed %d jobs (%v) while w1 holds a live lease", len(got), err)
	}
}

// Race #2: many workers polling the same table at the same instant.
func TestClaimConcurrentNeverDoubleClaims(t *testing.T) {
	q := testQueue(t)
	const jobs, workers = 300, 12
	enqueueN(t, q, "embed", jobs)

	var mu sync.Mutex
	seen := map[int64]string{}
	var wg sync.WaitGroup
	start := make(chan struct{})
	errc := make(chan error, workers)
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			name := fmt.Sprintf("w%d", w)
			for {
				got, err := q.Claim(context.Background(), "embed", name, 7, time.Minute)
				if err != nil {
					errc <- err
					return
				}
				if len(got) == 0 {
					return
				}
				mu.Lock()
				for _, j := range got {
					if prev, dup := seen[j.ID]; dup {
						mu.Unlock()
						errc <- fmt.Errorf("job %d claimed by %s and %s", j.ID, prev, name)
						return
					}
					seen[j.ID] = name
				}
				mu.Unlock()
			}
		}()
	}
	close(start)
	wg.Wait()
	close(errc)
	for err := range errc {
		t.Fatal(err)
	}
	if len(seen) != jobs {
		t.Fatalf("claimed %d distinct jobs, want %d", len(seen), jobs)
	}
}

// A crashed worker never renews its lease; the job must come back.
func TestClaimReclaimsExpiredLease(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	mustClaimOne(t, q, "embed", "crashed", 200*time.Millisecond)

	time.Sleep(400 * time.Millisecond)
	j := mustClaimOne(t, q, "embed", "rescuer", time.Minute)
	if j.ID != id || j.Attempt != 2 || j.LockedBy != "rescuer" {
		t.Fatalf("reclaimed = %+v; want id %d attempt 2 owner rescuer", j, id)
	}
}

func TestClaimSkipsExhaustedExpiredJob(t *testing.T) {
	q := testQueue(t)
	mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a", MaxAttempts: 1})
	mustClaimOne(t, q, "embed", "crashed", 100*time.Millisecond)
	time.Sleep(250 * time.Millisecond)
	got, err := q.Claim(context.Background(), "embed", "w", 10, time.Minute)
	if err != nil || len(got) != 0 {
		t.Fatalf("claimed %d jobs (%v); an expired job with no attempts left must not run again", len(got), err)
	}
}

// ---------- Issue: complete/fail with fencing, retries, dead-letter ----------

func TestCompleteMarksDone(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	j := mustClaimOne(t, q, "embed", "w", time.Minute)
	if err := q.Complete(context.Background(), j); err != nil {
		t.Fatalf("Complete: %v", err)
	}
	got := mustGet(t, q, id)
	if got.Status != StatusDone || got.LeaseUntil != nil {
		t.Fatalf("after Complete = status %q lease %v; want done, nil", got.Status, got.LeaseUntil)
	}
	if err := q.Complete(context.Background(), j); !errors.Is(err, ErrLostLease) {
		t.Fatalf("second Complete err = %v, want ErrLostLease", err)
	}
}

// Race #3: a slow worker comes back after its lease expired and the job was
// reclaimed. Its late result must be rejected.
func TestFencingRejectsZombieWorker(t *testing.T) {
	q := testQueue(t)
	ctx := context.Background()
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	zombie := mustClaimOne(t, q, "embed", "zombie", 150*time.Millisecond)
	time.Sleep(300 * time.Millisecond)
	fresh := mustClaimOne(t, q, "embed", "fresh", time.Minute)

	for name, err := range map[string]error{
		"Complete":  q.Complete(ctx, zombie),
		"Fail":      q.Fail(ctx, zombie, errors.New("late")),
		"Heartbeat": q.Heartbeat(ctx, zombie, time.Minute),
		"Release":   q.Release(ctx, zombie),
	} {
		if !errors.Is(err, ErrLostLease) {
			t.Errorf("zombie %s err = %v, want ErrLostLease", name, err)
		}
	}
	if got := mustGet(t, q, id); got.Status != StatusRunning || got.LockedBy != "fresh" || got.Attempt != 2 {
		t.Fatalf("zombie changed the job: %+v", got)
	}
	if err := q.Complete(ctx, fresh); err != nil {
		t.Fatalf("fresh Complete: %v", err)
	}
}

func TestFailSchedulesRetryWithBackoff(t *testing.T) {
	q := New(testDB(t), Options{BackoffBase: 2 * time.Second, BackoffMax: time.Minute})
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	j := mustClaimOne(t, q, "embed", "w", time.Minute)
	before := time.Now()
	if err := q.Fail(context.Background(), j, errors.New("TEI 503")); err != nil {
		t.Fatalf("Fail: %v", err)
	}
	got := mustGet(t, q, id)
	if got.Status != StatusPending || got.LastError != "TEI 503" || got.LeaseUntil != nil || got.LockedBy != "" {
		t.Fatalf("after Fail = %+v; want pending, last_error set, lease cleared", got)
	}
	// attempt 1, base 2s → 2s × [0.5, 1.5) = [1s, 3s)
	if d := got.RunAt.Sub(before); d < 900*time.Millisecond || d > 3100*time.Millisecond {
		t.Fatalf("retry scheduled %v later, want in [1s, 3s)", d)
	}
	if again, _ := q.Claim(context.Background(), "embed", "w", 1, time.Minute); len(again) != 0 {
		t.Fatal("job claimable again before its backoff elapsed")
	}
}

func TestFailExhaustedGoesToFailed(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a", MaxAttempts: 2})
	ctx := context.Background()
	for attempt := 1; attempt <= 2; attempt++ {
		var j Job
		eventually(t, 2*time.Second, "job claimable for retry", func() bool {
			got, err := q.Claim(ctx, "embed", "w", 1, time.Minute)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) == 1 {
				j = got[0]
				return true
			}
			return false
		})
		if j.Attempt != attempt {
			t.Fatalf("attempt = %d, want %d", j.Attempt, attempt)
		}
		if err := q.Fail(ctx, j, fmt.Errorf("boom %d", attempt)); err != nil {
			t.Fatal(err)
		}
	}
	if got := mustGet(t, q, id); got.Status != StatusFailed || got.LastError != "boom 2" {
		t.Fatalf("after last attempt = status %q error %q; want failed, boom 2", got.Status, got.LastError)
	}
}

func TestPermanentErrorSkipsRetries(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a", MaxAttempts: 5})
	j := mustClaimOne(t, q, "embed", "w", time.Minute)
	if err := q.Fail(context.Background(), j, Permanent(errors.New("corrupt batch"))); err != nil {
		t.Fatal(err)
	}
	if got := mustGet(t, q, id); got.Status != StatusFailed {
		t.Fatalf("status = %q, want failed on first Permanent error", got.Status)
	}
}

func TestReapExhaustedParksDeadLastAttempts(t *testing.T) {
	q := testQueue(t)
	dead := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "dead", MaxAttempts: 1})
	alive := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "alive", MaxAttempts: 1})
	mustClaimOne(t, q, "embed", "crashed", 100*time.Millisecond) // takes "dead" (enqueued first)
	mustClaimOne(t, q, "embed", "healthy", time.Minute)          // takes "alive"
	time.Sleep(250 * time.Millisecond)

	n, err := q.ReapExhausted(context.Background())
	if err != nil || n != 1 {
		t.Fatalf("ReapExhausted = %d, %v; want 1, nil", n, err)
	}
	if got := mustGet(t, q, dead); got.Status != StatusFailed || got.LastError == "" {
		t.Fatalf("dead job = status %q error %q; want failed with a reason", got.Status, got.LastError)
	}
	if got := mustGet(t, q, alive); got.Status != StatusRunning {
		t.Fatalf("job with a live lease was reaped: %q", got.Status)
	}
}

// ---------- Issue: worker runtime (Release / Heartbeat primitives) ----------

func TestReleaseDoesNotConsumeAttempt(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	j := mustClaimOne(t, q, "embed", "w", time.Minute)
	if err := q.Release(context.Background(), j); err != nil {
		t.Fatalf("Release: %v", err)
	}
	got := mustGet(t, q, id)
	if got.Status != StatusPending || got.Attempt != 0 || got.LeaseUntil != nil {
		t.Fatalf("after Release = %+v; want pending, attempt 0, no lease", got)
	}
	if again := mustClaimOne(t, q, "embed", "other", time.Minute); again.ID != id {
		t.Fatal("released job not immediately claimable")
	}
}

func TestHeartbeatExtendsLease(t *testing.T) {
	q := testQueue(t)
	mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "a"})
	j := mustClaimOne(t, q, "embed", "w1", 300*time.Millisecond)
	for range 4 {
		time.Sleep(150 * time.Millisecond)
		if err := q.Heartbeat(context.Background(), j, 300*time.Millisecond); err != nil {
			t.Fatalf("Heartbeat: %v", err)
		}
	}
	// 600ms have passed: without heartbeats the lease would have expired twice.
	if got, _ := q.Claim(context.Background(), "embed", "w2", 1, time.Minute); len(got) != 0 {
		t.Fatal("w2 stole a job whose lease was being renewed")
	}
}

func jobIDs(js []Job) []int64 {
	out := make([]int64, len(js))
	for i, j := range js {
		out[i] = j.ID
	}
	return out
}
