# Backlog

Source of truth for GitHub issues. `scripts/create_issues.py` parses each `## ` section:
the heading is the title, the `labels:` and `milestone:` lines are metadata, the rest is the body.

<!-- ===================== M1: Data & baseline ===================== -->

## Bootstrap repo: Go module, Python env, docker-compose, CI
labels: infra, phase-1
milestone: M1 · Data & baseline

**Goal:** anyone can clone and run `docker compose up -d && make test`.

- [ ] Go module builds, `go test ./...` passes
- [ ] Python env (`uv` or pip) with ir_datasets, ranx, pyserini
- [ ] docker-compose: OpenSearch (security off), Qdrant, TEI embed, TEI rerank — all healthy
- [ ] CI: go vet + go test + ruff
- [ ] `.gitignore` covers `data/`, `runs/`, model caches

**Done when:** fresh clone → green CI and all containers healthy.

## Download MS MARCO passage v1 and profile it
labels: data, phase-1
milestone: M1 · Data & baseline

**Goal:** know the data before indexing it.

- [ ] Load `msmarco-passage`, `msmarco-passage/dev/small`, `msmarco-passage/trec-dl-2019/judged` via ir_datasets
- [ ] Record: passage count, length distribution (tokens), queries count, relevant-per-query distribution
- [ ] Note disk usage of the cached data

**Done when:** a short "Data profile" section exists in `docs/EXPERIMENTS.md`.

## Evaluation harness (TREC runs + ranx)
labels: eval, phase-1
milestone: M1 · Data & baseline

**Goal:** one command scores any run file.

- [ ] `python/eval/run_eval.py --qrels X --run Y` → MRR@10, R@100, R@1000, nDCG@10
- [ ] Supports multiple runs side by side + significance test (ranx `compare`)
- [ ] Unit check: a perfect run built from qrels scores MRR@10 = 1.0

**Done when:** harness scores a hand-made run correctly.

## Reproduce Pyserini BM25 reference baseline on full corpus
labels: eval, baseline, phase-1
milestone: M1 · Data & baseline

**Goal:** a trusted number to validate everything else against.

- [ ] Run Pyserini prebuilt `msmarco-v1-passage` index, BM25 k1=0.82 b=0.68, top-1000, dev/small
- [ ] Score with our harness; compare with Pyserini's published figure
- [ ] Record in EXPERIMENTS.md with exact command

**Done when:** our harness reproduces the published BM25 MRR@10 within ±0.002.

## Build deterministic evaluation subset
labels: data, phase-1
milestone: M1 · Data & baseline

**Goal:** a 100K–500K-passage corpus where metrics stay meaningful.

- [ ] Pick N queries (default 1,000) from dev/small with fixed seed
- [ ] Include all relevant passages + BM25 top-100 per query (hard negatives) + random filler to target size
- [ ] Write `corpus.jsonl`, `queries.tsv`, `qrels.trec`, `manifest.json`
- [ ] Re-score the Pyserini run restricted to the subset (sanity number)

**Done when:** `make subset` is reproducible byte-for-byte with the same seed.

<!-- ===================== M2: Retrievers & query service ===================== -->

## BM25 in OpenSearch + Go ingest CLI
labels: go, retrieval, phase-1
milestone: M2 · Retrievers & query service

- [ ] Index mapping (english analyzer; document it) and BM25 similarity with k1/b configurable
- [ ] `cmd/ingest -target opensearch` with bulk API, configurable batch size and concurrency
- [ ] Batch run on subset queries → TREC run file

**Done when:** OpenSearch BM25 is within ±0.005 MRR@10 of Pyserini on the same subset (or the gap is explained — tokenization/stemming).

## Embedding service + throughput benchmark
labels: models, phase-1
milestone: M2 · Retrievers & query service

- [ ] TEI serving `BAAI/bge-small-en-v1.5`
- [ ] Go client with batching
- [ ] Benchmark passages/sec on CPU vs a rented GPU, across batch sizes (8…256)

**Done when:** throughput table in EXPERIMENTS.md + projected time/cost to embed 8.8M.

## Dense ingest into Qdrant (resumable, idempotent)
labels: go, retrieval, phase-1
milestone: M2 · Retrievers & query service

- [ ] `cmd/ingest -target qdrant`: read corpus → embed → upsert, ID = passage ID
- [ ] Checkpoint file; restart after kill -9 continues without duplicates
- [ ] Worker pool with bounded concurrency + backpressure

**Done when:** kill the process mid-run, restart, final count equals corpus size exactly.

## Dense retrieval evaluation + query-prefix ablation
labels: eval, retrieval, phase-1
milestone: M2 · Retrievers & query service

- [ ] Run dense retrieval top-1000 for subset queries
- [ ] Ablation: with vs without the bge query instruction prefix
- [ ] Per-query comparison vs BM25: where does each win? Save 10 examples of each

**Done when:** rows 3–4 of the Phase 1 table are filled + qualitative examples written.

## Go query service: /search with bm25 | dense | hybrid
labels: go, serving, phase-1
milestone: M2 · Retrievers & query service

- [ ] HTTP API per ARCHITECTURE.md contract
- [ ] Parallel fan-out to BM25 and dense with per-call timeouts (errgroup + context)
- [ ] Per-stage `timings_ms` in every response
- [ ] Batch mode writes TREC run files (same code path as online)
- [ ] Graceful degradation: if one retriever times out, return the other's results + flag

**Done when:** batch-mode runs for all three modes score identically to the offline scripts.

<!-- ===================== M3: Hybrid & reranking ===================== -->

## Reciprocal rank fusion + parameter sweep
labels: go, retrieval, phase-1
milestone: M3 · Hybrid & reranking

- [ ] `internal/fusion.RRF` with unit tests (provided skeleton)
- [ ] Sweep rrf_k ∈ {10, 30, 60, 100} × first_stage_depth ∈ {50, 100, 200, 1000}
- [ ] Compare against weighted-sum of min-max-normalized scores

**Done when:** RRF sweep table filled; default parameters justified in one sentence.

## Reranker service + integration
labels: models, go, phase-1
milestone: M3 · Hybrid & reranking

- [ ] TEI serving `cross-encoder/ms-marco-MiniLM-L6-v2` (/rerank)
- [ ] Go client; `rerank_depth` parameter on /search
- [ ] Passage text fetched for candidates (decide: store text in Qdrant payload or OpenSearch `_source`)

**Done when:** hybrid + rerank run produced and scored.

## Rerank depth vs latency experiment
labels: eval, serving, phase-1
milestone: M3 · Hybrid & reranking

- [ ] rerank_depth ∈ {20, 50, 100, 200}: MRR@10 and rerank latency for each
- [ ] MiniLM-L6 vs L12: quality vs latency
- [ ] Plot quality-vs-latency curve

**Done when:** you can state "reranking top-N gives X quality at Y ms" with data.

## First-stage recall ceiling analysis
labels: eval, phase-1
milestone: M3 · Hybrid & reranking

- [ ] For each first stage (BM25, dense, hybrid): Recall@depth = upper bound for the reranker
- [ ] Show reranked MRR@10 vs ceiling

**Done when:** one chart explaining why hybrid first-stage matters for reranking.

## Compare bge-base-en-v1.5 (768d) vs bge-small (384d)
labels: models, eval, phase-1
milestone: M3 · Hybrid & reranking

- [ ] Re-embed subset with bge-base, rerun dense + hybrid + rerank
- [ ] Record quality delta vs 2× memory + embedding-time cost

**Done when:** row 5 filled + one-line verdict on whether bigger is worth it.

<!-- ===================== M4: Phase 1 write-up ===================== -->

## Latency instrumentation + small load test
labels: serving, phase-1
milestone: M4 · Phase 1 write-up

- [ ] Prometheus metrics: per-stage histograms
- [ ] k6 script: 1, 10, 50 concurrent users; record p50/p99 per mode
- [ ] Identify the bottleneck stage

**Done when:** latency table + bottleneck identified (expected: reranker).

## Phase 1 README results + write-up
labels: docs, phase-1
milestone: M4 · Phase 1 write-up

- [ ] Headline results table in README
- [ ] 3–5 findings, each backed by a number
- [ ] Short blog post draft (one surprising finding as the hook)

**Done when:** a stranger can understand the results in 2 minutes from the README.

<!-- ===================== Future phases (epics) ===================== -->

## [Epic] Phase 2 — Kafka ingestion pipeline to 8.8M passages
labels: epic, phase-2
milestone: Phase 2 · Ingestion at scale

Producer → Kafka → embed workers → upsert. Per-partition checkpoints, idempotent upserts, dead-letter topic.
Measure throughput, GPU utilization, and cost per 1M passages. Break into issues when Phase 1 is done.

## [Epic] Phase 3 — Index at scale: quantization, HNSW tuning, sharding
labels: epic, phase-3
milestone: Phase 3 · Index at scale

Memory math, fp32 vs int8 vs binary quantization (memory / recall / latency), HNSW m/ef sweeps,
2–3 shard layout, Qdrant vs pgvector comparison. Index build time at 1M / 5M / 8.8M.

## [Epic] Phase 4 — Serving under load
labels: epic, phase-4
milestone: Phase 4 · Serving under load

k6 load tests at full scale, reranker batching and depth tuning, caching, incremental updates/deletes,
blue/green index swap for embedding-model upgrades with zero downtime.

## [Epic] Phase 5 — Multilingual (Uzbek / Russian) + LLM answer generation
labels: epic, phase-5
milestone: Phase 5 · Extensions

lex.uz corpus (Uzbek Latin/Cyrillic + Russian), multilingual embeddings (e.g. bge-m3), hand-built eval set.
Answer generation with citations on top of retrieval, with faithfulness evaluation.
