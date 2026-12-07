//go:build integration

package jobs

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// runWorker starts q.Run in the background and returns a stop func that
// cancels it and waits for Run to return (failing the test on error/timeout).
func runWorker(t *testing.T, q *Queue, cfg WorkerConfig, h Handler) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- q.Run(ctx, cfg, h) }()
	var once sync.Once
	stop = func() {
		once.Do(func() {
			cancel()
			select {
			case err := <-done:
				if err != nil {
					t.Errorf("Run returned %v, want nil after cancel", err)
				}
			case <-time.After(cfg.DrainTimeout + 5*time.Second):
				t.Errorf("Run did not return within DrainTimeout+5s of cancel")
			}
		})
	}
	t.Cleanup(stop)
	return stop
}

func cfg(worker string) WorkerConfig {
	return WorkerConfig{
		Queue: "embed", WorkerID: worker, Concurrency: 4,
		Lease: 2 * time.Second, HeartbeatEvery: 500 * time.Millisecond,
		PollInterval: 20 * time.Millisecond, DrainTimeout: time.Second,
	}
}

func TestRunRejectsInvalidConfig(t *testing.T) {
	q := testQueue(t)
	for name, c := range map[string]WorkerConfig{
		"no queue":           {WorkerID: "w"},
		"no worker id":       {Queue: "embed"},
		"heartbeat >= lease": {Queue: "embed", WorkerID: "w", Lease: time.Second, HeartbeatEvery: time.Second},
	} {
		if err := q.Run(context.Background(), c, func(context.Context, Job) error { return nil }); err == nil {
			t.Errorf("%s: Run returned nil, want a config error", name)
		}
	}
}

func TestRunProcessesEveryJobOnce(t *testing.T) {
	q := testQueue(t)
	enqueueN(t, q, "embed", 100)
	var mu sync.Mutex
	calls := map[int64]int{}
	runWorker(t, q, cfg("w1"), func(_ context.Context, j Job) error {
		mu.Lock()
		calls[j.ID]++
		mu.Unlock()
		return nil
	})
	eventually(t, 10*time.Second, "100 jobs done", func() bool { return statusCount(t, q, "embed", StatusDone) == 100 })
	mu.Lock()
	defer mu.Unlock()
	for id, n := range calls {
		if n != 1 {
			t.Errorf("job %d handled %d times, want 1 (no crashes in this test)", id, n)
		}
	}
}

func TestRunRespectsConcurrency(t *testing.T) {
	q := testQueue(t)
	enqueueN(t, q, "embed", 40)
	var inFlight, peak atomic.Int32
	c := cfg("w1")
	c.Concurrency = 3
	runWorker(t, q, c, func(context.Context, Job) error {
		n := inFlight.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(20 * time.Millisecond)
		inFlight.Add(-1)
		return nil
	})
	eventually(t, 10*time.Second, "40 jobs done", func() bool { return statusCount(t, q, "embed", StatusDone) == 40 })
	if p := peak.Load(); p > 3 {
		t.Fatalf("peak concurrency %d, want <= 3", p)
	}
	if st := statusCount(t, q, "embed", StatusRunning); st != 0 {
		t.Fatalf("%d jobs still running: worker claimed more than it had slots for", st)
	}
}

func TestRunRetriesTransientErrors(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "flaky"})
	var calls atomic.Int32
	runWorker(t, q, cfg("w1"), func(_ context.Context, j Job) error {
		if calls.Add(1) < 3 {
			return errors.New("TEI 429")
		}
		return nil
	})
	eventually(t, 5*time.Second, "flaky job done", func() bool { return mustGet(t, q, id).Status == StatusDone })
	if got := mustGet(t, q, id).Attempt; got != 3 {
		t.Fatalf("attempt = %d, want 3 (two failures, then success)", got)
	}
}

func TestRunRecoversHandlerPanic(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "panics", MaxAttempts: 1})
	runWorker(t, q, cfg("w1"), func(context.Context, Job) error { panic("nil map") })
	eventually(t, 5*time.Second, "panicking job failed", func() bool { return mustGet(t, q, id).Status == StatusFailed })
}

// Lease 300ms, job takes 1.2s: only heartbeats keep a second worker away.
func TestRunHeartbeatsLongJobs(t *testing.T) {
	q := testQueue(t)
	id := mustEnqueue(t, q, EnqueueParams{Queue: "embed", DedupeKey: "slow"})
	var calls atomic.Int32
	slow := func(ctx context.Context, j Job) error {
		calls.Add(1)
		select {
		case <-time.After(1200 * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	c := cfg("w1")
	c.Lease, c.HeartbeatEvery = 300*time.Millisecond, 100*time.Millisecond
	runWorker(t, q, c, slow)
	time.Sleep(50 * time.Millisecond)
	c2 := c
	c2.WorkerID = "w2"
	runWorker(t, q, c2, slow)

	eventually(t, 5*time.Second, "slow job done", func() bool { return mustGet(t, q, id).Status == StatusDone })
	if n := calls.Load(); n != 1 {
		t.Fatalf("handler ran %d times, want 1: heartbeats must keep the lease alive", n)
	}
}

// Graceful shutdown, part 1: short jobs finish during the drain.
func TestRunDrainsInFlightJobsOnShutdown(t *testing.T) {
	q := testQueue(t)
	enqueueN(t, q, "embed", 4)
	started := make(chan struct{}, 4)
	stop := runWorker(t, q, cfg("w1"), func(context.Context, Job) error {
		started <- struct{}{}
		time.Sleep(200 * time.Millisecond) // finishes well within DrainTimeout (1s)
		return nil
	})
	for range 4 {
		<-started
	}
	stop()
	if got := statusCount(t, q, "embed", StatusDone); got != 4 {
		t.Fatalf("%d jobs done after drain, want 4", got)
	}
}

// Graceful shutdown, part 2: work that can't finish is handed back, not lost
// and not charged as a failed attempt.
func TestRunReleasesUnfinishedJobsAfterDrainTimeout(t *testing.T) {
	q := testQueue(t)
	ids := enqueueN(t, q, "embed", 2)
	started := make(chan struct{}, 2)
	c := cfg("w1")
	c.DrainTimeout = 200 * time.Millisecond
	stop := runWorker(t, q, c, func(ctx context.Context, j Job) error {
		started <- struct{}{}
		<-ctx.Done() // a long job that only stops when told to
		return ctx.Err()
	})
	<-started
	<-started
	stop()
	for _, id := range ids {
		if got := mustGet(t, q, id); got.Status != StatusPending || got.Attempt != 0 {
			t.Errorf("job %d after shutdown = status %q attempt %d; want pending, 0 (released)", id, got.Status, got.Attempt)
		}
	}
}

func TestRunStopsClaimingOnShutdown(t *testing.T) {
	q := testQueue(t)
	stop := runWorker(t, q, cfg("w1"), func(context.Context, Job) error { return nil })
	stop()
	enqueueN(t, q, "embed", 5)
	time.Sleep(200 * time.Millisecond)
	if got := statusCount(t, q, "embed", StatusPending); got != 5 {
		t.Fatalf("%d pending, want 5: a stopped worker must not claim", got)
	}
}
