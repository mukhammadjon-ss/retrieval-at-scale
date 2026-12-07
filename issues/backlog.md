# Backlog

Source of truth for GitHub issues. `scripts/create_issues.py` parses each `## ` section:
the heading is the title, the `labels:` and `milestone:` lines are metadata, the rest is the body.

<!-- ===================== M1: Data & baseline ===================== -->

## Bootstrap repo: Go module, Python env, docker-compose, CI
labels: infra, phase-1
milestone: M1 · Data & baseline

**Goal:** anyone can clone and run `docker compose up -d && make test`.

- [ ] Go module builds and `go vet ./...` passes; `go test ./...` compiles
  (spec tests for unimplemented issues are expected to fail until those issues are done)
- [ ] Python env (`uv` or pip) with ir_datasets, ranx, pyserini
- [ ] docker-compose: OpenSearch (security off), Qdrant, TEI embed, TEI rerank — all healthy
- [ ] CI: go vet + go test + ruff
- [ ] `.gitignore` covers `data/`, `runs/`, model caches

**Done when:** fresh clone → `go build ./... && go vet ./...` green, tests compile, and all containers healthy
(Apple Silicon: TEI images are amd64-only; use `platform: linux/amd64` or run TEI natively with Metal).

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

<!-- ===================== Phase 2: job queue + ingestion ===================== -->

## Job queue: schema + idempotent enqueue
labels: go, jobs, phase-2
milestone: Phase 2 · Ingestion at scale

**Goal:** a jobs table where creating the same job twice, even from 30 replicas at once, yields exactly one job.

- [ ] Design `internal/jobs/schema.sql` (idempotent; unqualified table names); write the decisions in ARCHITECTURE.md
- [ ] `Enqueue` / `EnqueueTx` with `INSERT ... ON CONFLICT (dedupe_key) DO NOTHING` and returning the existing ID on conflict
- [ ] `Get`, `Stats`
- [ ] Think through: why does `ON CONFLICT DO NOTHING ... RETURNING` return no row on conflict, and how do you get the ID then?

**Done when:** `TestEnqueue*`, `TestGetUnknownIsErrNotFound`, `TestStatsCountsByStatus` pass (`make test-jobs`).

## Job queue: claim with SKIP LOCKED + leases
labels: go, jobs, phase-2
milestone: Phase 2 · Ingestion at scale

**Goal:** many workers poll one table and never receive the same job; a crashed worker's job comes back.

- [ ] `Claim`: one `UPDATE ... WHERE id IN (SELECT ... FOR UPDATE SKIP LOCKED) RETURNING *`
- [ ] Claimable = pending and due, or running with an expired lease; and attempts left
- [ ] Order by `run_at, id`; respect `limit`
- [ ] `EXPLAIN ANALYZE` the claim query with 10K jobs; confirm it uses your partial index; paste the plan in EXPERIMENTS.md
- [ ] Write down: what happens without `SKIP LOCKED`? With `FOR UPDATE` but no `SKIP LOCKED`? With only `SELECT` then `UPDATE`?

**Done when:** `TestClaim*` pass, including `TestClaimConcurrentNeverDoubleClaims` under `-race`.

## Job queue: complete/fail with fencing, retries, dead-letter
labels: go, jobs, phase-2
milestone: Phase 2 · Ingestion at scale

**Goal:** late results from zombie workers are rejected; failures retry with backoff; hopeless jobs park as `failed`.

- [ ] `Backoff`: exponential, capped, jittered, overflow-safe
- [ ] `Complete` / `Fail` fenced on `(id, attempt, status='running')`; return `ErrLostLease` when 0 rows match
- [ ] `Fail`: retry with `run_at = now() + backoff`, or `failed` when attempts are exhausted or the error is `Permanent`
- [ ] `ReapExhausted` for workers that died on their last attempt

**Done when:** `TestBackoff*`, `TestCompleteMarksDone`, `TestFencingRejectsZombieWorker`, `TestFail*`, `TestPermanentErrorSkipsRetries`, `TestReapExhaustedParksDeadLastAttempts` pass.

## Worker runtime: concurrency, heartbeats, graceful shutdown
labels: go, jobs, phase-2
milestone: Phase 2 · Ingestion at scale

**Goal:** `jobs.Run` is a worker you can deploy N times and roll without losing or double-charging work.

- [ ] `Release` and `Heartbeat` primitives (fenced)
- [ ] Bounded concurrency; claim only free slots; poll interval when idle
- [ ] Per-job heartbeat goroutine; on `ErrLostLease` cancel that handler's ctx
- [ ] Panic recovery → `Fail`
- [ ] On ctx cancel: stop claiming → drain up to `DrainTimeout` → cancel + `Release` the rest → return
- [ ] Wire SIGTERM/SIGINT with `signal.NotifyContext` in `cmd/worker`

**Done when:** `TestReleaseDoesNotConsumeAttempt`, `TestHeartbeatExtendsLease`, `TestRun*` pass.

## Chaos test: crashes never lose or duplicate work
labels: go, jobs, phase-2
milestone: Phase 2 · Ingestion at scale

**Goal:** prove the core invariant: under random crashes every job ends `done` and idempotent effects apply once per job.

- [ ] Make `TestChaosEveryJobDoneEffectsExactlyOnce` pass 20 times in a row (`-count=20`)
- [ ] Explain in ARCHITECTURE.md why delivery is at-least-once and where idempotency comes from

**Done when:** the chaos test is green and stable.

## Ingest planner: corpus → batch jobs
labels: go, phase-2
milestone: Phase 2 · Ingestion at scale

**Goal:** `cmd/plan` turns a corpus into ~8.8K batch jobs; re-running it is a no-op.

- [ ] `ingest.PlanBatches`, `ingest.DedupeKey` (spec: `internal/ingest/plan_test.go`)
- [ ] `cmd/plan`: count lines, enqueue one job per range with `BatchPayload`
- [ ] Run the planner from 3 shells at once: job count must equal the batch count
- [ ] A new `-run-id` (e.g. a new embedding model) re-ingests into a new collection

**Done when:** plan tests pass; concurrent planners create each batch exactly once.

## Embed worker: claim → embed → idempotent upsert
labels: go, phase-2, models
milestone: Phase 2 · Ingestion at scale

**Goal:** `cmd/worker` processes batches end to end; reprocessing a batch overwrites, never duplicates.

- [ ] `ingest.PointID` (spec in `plan_test.go`)
- [ ] Handler: read the line range → TEI embed (sub-batches) → Qdrant upsert by point ID → OpenSearch bulk index by `_id`
- [ ] Classify errors: TEI 429/503 and timeouts → retry; malformed JSONL line → `jobs.Permanent`
- [ ] Pass the job ctx to every HTTP call so lease loss / shutdown cancels in-flight requests
- [ ] Reuse the Phase 1 TEI / Qdrant / OpenSearch clients rather than duplicating them

**Done when:** a 100K-passage run with 3 workers ends with Qdrant and OpenSearch counts exactly 100K.

## Pipeline observability: progress, throughput, queue depth
labels: go, phase-2, serving
milestone: Phase 2 · Ingestion at scale

**Goal:** see a run's health while it runs.

- [ ] Prometheus `/metrics` on each worker: jobs claimed/completed/failed/released, handler duration, passages/s, lease losses
- [ ] Queue depth by status from `Stats` (exported by one worker or a tiny exporter)
- [ ] Prometheus + Grafana in docker compose; one dashboard JSON committed

**Done when:** a screenshot of the dashboard during a run is in EXPERIMENTS.md.

## Kill test: SIGKILL and rolling restarts during a 1M-passage run
labels: phase-2, eval
milestone: Phase 2 · Ingestion at scale

**Goal:** success criterion #4 in PROJECT.md, proven on the real pipeline.

- [ ] Script: run 4 workers; every 30s `docker kill` (SIGKILL) a random one and start a replacement
- [ ] Second script: rolling restart with SIGTERM (graceful) every 30s
- [ ] After each run: index counts = corpus size, 0 jobs `failed`, 0 jobs stuck `running`
- [ ] Record re-processed batches (attempt > 1) and the time lost to lease expiry vs graceful release

**Done when:** both scripts end with exact counts; numbers recorded in EXPERIMENTS.md.

## Job table hygiene at scale
labels: phase-2, jobs
milestone: Phase 2 · Ingestion at scale

**Goal:** know what a busy jobs table does to Postgres.

- [ ] Stress test: 1M tiny jobs through the queue; watch dead tuples (`pg_stat_user_tables`), table/index size, claim latency
- [ ] Tune autovacuum for the jobs table; compare before/after
- [ ] Decide what happens to `done` rows (delete in batches, or partition by time and drop)
- [ ] Measure connection count with N workers; decide on pool sizes / PgBouncer

**Done when:** findings + chosen settings written in EXPERIMENTS.md and ARCHITECTURE.md.

## Full-corpus ingestion: 8.8M passages, throughput and cost
labels: phase-2, eval, models
milestone: Phase 2 · Ingestion at scale

**Goal:** success criteria #3 and #6.

- [ ] Rent a GPU box; TEI GPU image; find the worker count / batch size where GPU utilization plateaus
- [ ] Ingest the full corpus; record wall time, passages/s, GPU hours, cost per 1M passages
- [ ] Spot-check: Phase 1 eval queries return the same top results on the full index

**Done when:** scale table row (8.8M) in EXPERIMENTS.md and README.

## (Optional) Kafka variant: compare with the Postgres queue
labels: phase-2, eval
milestone: Phase 2 · Ingestion at scale

**Goal:** an informed answer to "why not Kafka?"

- [ ] Producer → topic (partitioned) → consumer group; commit offsets only after upsert
- [ ] Same kill test; compare duplicates, recovery time, throughput, operational effort
- [ ] Write the comparison in ARCHITECTURE.md (ADR #6 follow-up)

**Done when:** comparison table written.

<!-- ===================== Future phases (epics) ===================== -->

## [Epic] Phase 2 — Postgres job-queue ingestion pipeline to 8.8M passages
labels: epic, phase-2
milestone: Phase 2 · Ingestion at scale

Planner → Postgres job queue (~8.8K batch jobs) → N worker replicas (claim → embed → upsert).
Leases, heartbeats, fencing, retries with backoff, dead-letter status, graceful shutdown, idempotent upserts
keyed by passage ID. Measure throughput, GPU utilization, and cost per 1M passages.
Why Postgres instead of Kafka: see ADR #6 in docs/ARCHITECTURE.md. Kafka stays as an optional comparison.

Specs are in code: `internal/jobs` (stubs + tests; `make test-jobs`) and `internal/ingest`.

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
