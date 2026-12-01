// Package fusion combines ranked lists from multiple retrievers.
package fusion

import "sort"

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
// Each input list must be ordered best-first. depth limits how many hits of each
// list are considered (<= 0 means all). Scores of the inputs are ignored — only
// ranks matter, which is why RRF needs no score calibration between retrievers.
// Ties are broken by ID so output is deterministic.
func RRF(k, depth int, lists ...[]Hit) []Hit {
	if k <= 0 {
		k = DefaultK
	}
	scores := make(map[string]float64)
	for _, list := range lists {
		seen := make(map[string]bool, len(list))
		for i, h := range list {
			if depth > 0 && i >= depth {
				break
			}
			if seen[h.ID] { // a duplicate within one list counts once, at its best rank
				continue
			}
			seen[h.ID] = true
			scores[h.ID] += 1.0 / float64(k+i+1)
		}
	}

	out := make([]Hit, 0, len(scores))
	for id, s := range scores {
		out = append(out, Hit{ID: id, Score: s})
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Score != out[b].Score {
			return out[a].Score > out[b].Score
		}
		return out[a].ID < out[b].ID
	})
	return out
}
