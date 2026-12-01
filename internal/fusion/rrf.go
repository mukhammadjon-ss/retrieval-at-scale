// Package fusion combines ranked lists from multiple retrievers.
package fusion

// Hit is one ranked result. Score meaning depends on the producer.
type Hit struct {
	ID    string
	Score float64
}

// DefaultK is the smoothing constant from the original RRF paper (Cormack et al., 2009).
const DefaultK = 60

// RRF fuses ranked lists with reciprocal rank fusion:
//
//	score(d) = Σ_lists 1 / (k + rank(d))    (rank is 1-based)
//
// Spec (see rrf_test.go — make all tests pass):
//   - Each input list is ordered best-first; input scores are ignored, only ranks matter.
//   - depth limits how many hits of each list are considered (<= 0 means all).
//   - k <= 0 means DefaultK.
//   - A duplicate ID within one list counts once, at its best rank.
//   - Output is sorted by fused score descending; ties broken by ID ascending (deterministic).
//
// TODO(#11): implement.
func RRF(k, depth int, lists ...[]Hit) []Hit {
	return nil
}
