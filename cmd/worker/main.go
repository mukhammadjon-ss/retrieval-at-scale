// Command worker drains the ingest queue: claim a batch → read its lines →
// embed via TEI → upsert into Qdrant (and/or bulk-index into OpenSearch) keyed
// by passage ID → complete. Run as many replicas as you like; they coordinate
// only through Postgres. SIGTERM triggers a graceful drain (jobs.Run).
//
// Status: skeleton. Implemented in Phase 2 issue "Embed worker: claim → embed → idempotent upsert".
package main

import (
	"flag"
	"log"
	"os"
	"strconv"
	"time"
)

func main() {
	host, _ := os.Hostname()
	dsn := flag.String("dsn", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable", "Postgres DSN for the job queue")
	workerID := flag.String("id", host+"-"+strconv.Itoa(os.Getpid()), "unique worker ID")
	concurrency := flag.Int("concurrency", 4, "batches in flight in this process")
	lease := flag.Duration("lease", 2*time.Minute, "job lease; must exceed a normal batch time")
	drain := flag.Duration("drain", 20*time.Second, "graceful-shutdown drain timeout (< container stop timeout)")
	embedURL := flag.String("embed-url", "http://localhost:8081", "TEI embedding server")
	qdrantURL := flag.String("qdrant-url", "http://localhost:6333", "Qdrant HTTP API")
	osURL := flag.String("opensearch-url", "http://localhost:9200", "OpenSearch")
	metrics := flag.String("metrics-addr", ":9100", "Prometheus /metrics listen address")
	flag.Parse()

	log.Printf("worker id=%s concurrency=%d lease=%v drain=%v dsn=%s embed=%s qdrant=%s opensearch=%s metrics=%s: not implemented yet",
		*workerID, *concurrency, *lease, *drain, *dsn, *embedURL, *qdrantURL, *osURL, *metrics)
}
