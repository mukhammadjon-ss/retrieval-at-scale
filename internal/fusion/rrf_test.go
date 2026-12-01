package fusion

import (
	"math"
	"testing"
)

func ids(hits ...string) []Hit {
	out := make([]Hit, len(hits))
	for i, id := range hits {
		out[i] = Hit{ID: id}
	}
	return out
}

func mustLen(t *testing.T, got []Hit, n int) {
	t.Helper()
	if len(got) < n {
		t.Fatalf("got %d hits, want at least %d", len(got), n)
	}
}

func TestRRFScoreMatchesFormula(t *testing.T) {
	// d ranked 3rd by BM25 and 7th by dense, k=60 → 1/63 + 1/67.
	bm25 := ids("a", "b", "d", "c")
	dense := ids("x", "y", "z", "w", "v", "u", "d")
	got := RRF(60, 0, bm25, dense)

	want := 1.0/63 + 1.0/67
	for _, h := range got {
		if h.ID == "d" {
			if math.Abs(h.Score-want) > 1e-12 {
				t.Fatalf("score(d) = %v, want %v", h.Score, want)
			}
			return
		}
	}
	t.Fatal("d missing from fused results")
}

func TestRRFAgreementWins(t *testing.T) {
	// "both" is 2nd in each list; each list's #1 appears only once.
	got := RRF(60, 0, ids("only-bm25", "both"), ids("only-dense", "both"))
	mustLen(t, got, 1)
	if got[0].ID != "both" {
		t.Fatalf("top = %s, want both (appears in both lists)", got[0].ID)
	}
}

func TestRRFDepthLimitsCandidates(t *testing.T) {
	got := RRF(60, 2, ids("a", "b", "c"))
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
}

func TestRRFDeterministicTies(t *testing.T) {
	got := RRF(60, 0, ids("b"), ids("a"))
	mustLen(t, got, 2)
	if got[0].ID != "a" || got[1].ID != "b" {
		t.Fatalf("tie order = %s,%s, want a,b", got[0].ID, got[1].ID)
	}
}

func TestRRFDuplicateInOneList(t *testing.T) {
	got := RRF(60, 0, ids("a", "a"))
	mustLen(t, got, 1)
	if want := 1.0 / 61; math.Abs(got[0].Score-want) > 1e-12 {
		t.Fatalf("score = %v, want %v (duplicate counted once)", got[0].Score, want)
	}
}

func TestRRFDefaultK(t *testing.T) {
	got := RRF(0, 0, ids("a"))
	mustLen(t, got, 1)
	if want := 1.0 / 61; math.Abs(got[0].Score-want) > 1e-12 {
		t.Fatalf("score = %v, want %v with default k", got[0].Score, want)
	}
}
