// Command plan splits a corpus into batch jobs on the Postgres job queue.
// Safe to run many times and from many replicas at once: every batch has a
// dedupe key, so a re-run enqueues nothing new.
//
// Status: skeleton. Implemented in Phase 2 issue "Ingest planner: corpus → batch jobs".
package main

import (
	"flag"
	"log"
)

func main() {
	dsn := flag.String("dsn", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable", "Postgres DSN for the job queue")
	corpus := flag.String("corpus", "data/subset/corpus.jsonl", "corpus JSONL ({id, text} per line)")
	runID := flag.String("run-id", "", "ingestion run ID, e.g. bge-small-v1 (required)")
	batch := flag.Int("batch", 1000, "passages per job")
	target := flag.String("target", "both", "qdrant | opensearch | both")
	flag.Parse()

	if *runID == "" {
		log.Fatal("-run-id is required")
	}
	log.Printf("plan run=%s corpus=%s batch=%d target=%s dsn=%s: not implemented yet",
		*runID, *corpus, *batch, *target, *dsn)
}
