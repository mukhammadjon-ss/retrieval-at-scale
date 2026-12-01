// Command ingest loads data/subset/corpus.jsonl into OpenSearch (BM25) or Qdrant (dense).
//
// Status: skeleton. Implemented in issues "BM25 in OpenSearch + Go ingest CLI" and
// "Dense ingest into Qdrant (resumable, idempotent)".
package main

import (
	"flag"
	"log"
)

func main() {
	target := flag.String("target", "", "opensearch | qdrant")
	corpus := flag.String("corpus", "data/subset/corpus.jsonl", "corpus JSONL ({id, text} per line)")
	batch := flag.Int("batch", 256, "documents per bulk request / embedding batch")
	workers := flag.Int("workers", 4, "concurrent workers")
	flag.Parse()

	switch *target {
	case "opensearch", "qdrant":
		log.Printf("ingest target=%s corpus=%s batch=%d workers=%d: not implemented yet",
			*target, *corpus, *batch, *workers)
	default:
		log.Fatal("-target must be opensearch or qdrant")
	}
}
