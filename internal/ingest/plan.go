// Package ingest holds the pure, testable parts of the Phase 2 ingestion
// pipeline: how a corpus is split into batch jobs and how passages map to
// stable, idempotent IDs. The I/O lives in cmd/plan and cmd/worker.
//
//	cmd/plan ──Enqueue (dedupe per batch)──▶ jobs (Postgres) ◀──Claim── cmd/worker ×N
//	                                                                      │ embed (TEI)
//	                                                                      ▼
//	                                                        upsert Qdrant + OpenSearch (by passage ID)
package ingest

import "errors"

// Queue is the job-queue name the planner fills and workers drain.
const Queue = "ingest"

// BatchRange is a half-open range [Start, End) of 0-based line numbers in the
// corpus JSONL file. One range = one job.
type BatchRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// BatchPayload is the JSON payload of one ingest job. Everything a worker
// needs is in the payload, so any replica can process any job.
type BatchPayload struct {
	RunID  string     `json:"run_id"`
	Corpus string     `json:"corpus"` // path, identical on every worker (shared volume)
	Range  BatchRange `json:"range"`
	Target string     `json:"target"` // "qdrant" | "opensearch" | "both"
}

// PlanBatches splits total lines into contiguous ranges of size lines; the
// last range may be shorter. Ranges cover [0, total) exactly, in order, with
// no gaps or overlaps. total <= 0 or size <= 0 → nil.
//
// TODO(Phase 2: "Ingest planner: corpus → batch jobs"): implement.
func PlanBatches(total, size int) []BatchRange {
	return nil
}

// DedupeKey is the job dedupe key for one batch of one run:
// "ingest:<runID>:<start>-<end>". Re-running the planner for the same run must
// enqueue nothing new; a new runID (e.g. a new embedding model) re-ingests.
//
// TODO(Phase 2: "Ingest planner: corpus → batch jobs"): implement.
func DedupeKey(runID string, r BatchRange) string {
	return ""
}

// ErrBadPassageID is returned by PointID for IDs that are not a base-10 uint64.
var ErrBadPassageID = errors.New("ingest: passage ID is not a uint64")

// PointID maps an MS MARCO passage ID ("7187158") to the Qdrant point ID.
// The mapping must be deterministic so that re-processing a batch overwrites
// the same points instead of creating duplicates: this is what makes the
// worker idempotent. Non-numeric, negative or overflowing IDs → ErrBadPassageID.
//
// TODO(Phase 2: "Embed worker: claim → embed → idempotent upsert"): implement.
func PointID(passageID string) (uint64, error) {
	return 0, errors.New("ingest: PointID not implemented")
}
