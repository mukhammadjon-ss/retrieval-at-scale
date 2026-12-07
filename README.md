# retrieval-at-scale

Hybrid retrieval (BM25 + dense + cross-encoder reranking) built from scratch in Go and Python,
measured on MS MARCO and scaled to 10M+ passages.

> Status: Phase 1 — correctness on an evaluation subset.

## Objectives and end product

See [docs/PROJECT.md](docs/PROJECT.md): why this exists, learning and career objectives,
the deliverables, success criteria, and non-goals.

## Results

See [docs/EXPERIMENTS.md](docs/EXPERIMENTS.md). Headline numbers will be summarized here as each phase completes.

## Architecture

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

## Quick start

```bash
# 1. Infrastructure (OpenSearch, Qdrant, embedding + rerank servers on CPU)
docker compose up -d

# 2. Python environment
python -m venv .venv && . .venv/bin/activate && pip install -r python/requirements.txt

# 3. Build the evaluation subset (downloads MS MARCO via ir_datasets on first run)
make subset

# 4. Reference BM25 baseline (Pyserini, full corpus; needs Java 21)
make bm25-reference

# 5. Go tests
make test
```

## Layout

```
cmd/ingest        Go: load corpus into OpenSearch + Qdrant
cmd/query         Go: /search service and batch run-file writer
cmd/plan, worker  Go: Phase 2 ingestion (planner + worker replicas)
internal/jobs     Postgres job queue (leases, fencing, retries, graceful shutdown)
internal/ingest   Batch planning and idempotent point IDs
internal/fusion   Reciprocal rank fusion
internal/retrieval Retriever interfaces and clients
python/eval       Subset building, reference baselines, evaluation
docs/             Architecture, experiments log
issues/           Backlog (source for GitHub issues)
scripts/          Tooling, incl. create_issues.py
```

## Data license

MS MARCO is released for non-commercial research use. Data is downloaded locally and never committed.
