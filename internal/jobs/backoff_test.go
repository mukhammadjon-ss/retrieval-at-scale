package jobs

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

// These tests need no database: `go test ./internal/jobs/`.

func TestBackoffDoublesPerAttempt(t *testing.T) {
	base, max := time.Second, time.Hour
	// jitter 0.5 → factor 1.0, so the result is the un-jittered delay.
	for attempt, want := range map[int]time.Duration{
		1: 1 * time.Second,
		2: 2 * time.Second,
		3: 4 * time.Second,
		4: 8 * time.Second,
	} {
		if got := Backoff(attempt, base, max, 0.5); got != want {
			t.Errorf("Backoff(%d) = %v, want %v", attempt, got, want)
		}
	}
}

func TestBackoffCapsAtMax(t *testing.T) {
	if got, want := Backoff(20, time.Second, time.Minute, 0.5), time.Minute; got != want {
		t.Fatalf("Backoff(20) = %v, want cap %v", got, want)
	}
}

func TestBackoffNoOverflowOnHugeAttempt(t *testing.T) {
	if got, want := Backoff(1000, time.Second, time.Minute, 0.5), time.Minute; got != want {
		t.Fatalf("Backoff(1000) = %v, want %v (2^999 must not overflow)", got, want)
	}
}

func TestBackoffJitterRange(t *testing.T) {
	base := 10 * time.Second
	if got, want := Backoff(1, base, time.Hour, 0), 5*time.Second; got != want {
		t.Errorf("jitter=0: got %v, want %v (factor 0.5)", got, want)
	}
	got := Backoff(1, base, time.Hour, 0.999999)
	if got < 14*time.Second || got >= 15*time.Second {
		t.Errorf("jitter→1: got %v, want in [14s, 15s) (factor → 1.5)", got)
	}
}

func TestBackoffAttemptBelowOne(t *testing.T) {
	if got, want := Backoff(0, time.Second, time.Hour, 0.5), time.Second; got != want {
		t.Fatalf("Backoff(0) = %v, want %v (treated as attempt 1)", got, want)
	}
}

func TestPermanentIsDetectableThroughWrapping(t *testing.T) {
	root := errors.New("bad batch")
	err := fmt.Errorf("handler: %w", Permanent(root))
	if !IsPermanent(err) {
		t.Fatal("IsPermanent(wrapped Permanent) = false, want true")
	}
	if !errors.Is(err, root) {
		t.Fatal("Permanent must keep the cause reachable via errors.Is")
	}
	if IsPermanent(root) {
		t.Fatal("IsPermanent(plain error) = true, want false")
	}
}
