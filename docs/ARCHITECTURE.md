# Architecture

## Goal

Build hybrid retrieval (BM25 + dense + reranker) **from scratch**, measure every step against
labeled data, then scale it to the full MS MARCO passage corpus (8.8M passages) and beyond 10M.

The project is organized in phases. Each phase must produce numbers before the next one starts.

| Phase | Scope | Output |
|---|---|---|
| 1. Correctness | 100K–500K-passage evaluation subset, BM25 / dense / hybrid / rerank | Quality table (MRR@10, R@100, R@1000, nDCG@10) |
| 2. Ingestion at scale | Postgres job queue + N worker replicas, batched GPU embedding, resumable | Throughput + cost per 1M passages |
| 3. Index at scale | Quantization (fp32/int8/binary), HNSW tuning, sharding | Memory / recall / latency curves |
| 4. Serving under load | Go query service, k6 load tests, reranker optimization | p50/p99 latency under concurrency |
| 5. Extensions | Multilingual (Uzbek/Russian), LLM answer generation | Bonus chapters |

## Components (Phase 1)

```mermaid
flowchart LR
    subgraph Offline
        DS[ir_datasets<br/>MS MARCO] --> SUB[build_subset.py]
        SUB --> CORPUS[(corpus.jsonl)]
        CORPUS --> ING[Go: cmd/ingest]
        ING --> OS[(OpenSearch<br/>BM25)]
        ING --> EMB[TEI: embed<br/>bge-small-en-v1.5]
        EMB --> ING
        ING --> QD[(Qdrant<br/>vectors)]
    end

    subgraph Online
        Q[query] --> API[Go: cmd/query]
        API -- parallel --> OS
        API -- parallel --> EMB
        EMB --> API
        API --> QD
        API --> RRF[fusion.RRF]
        RRF --> RR[TEI: rerank<br/>ms-marco-MiniLM-L6-v2]
        RR --> API
        API --> RES[ranked results]
    end

    subgraph Evaluation
        RUN[(runs/*.trec)] --> EVAL[run_eval.py<br/>ranx]
        QRELS[(qrels)] --> EVAL
        EVAL --> TABLE[docs/EXPERIMENTS.md]
    end
    API -. batch mode .-> RUN
```

### Language split

| Part | Language | Why |
|---|---|---|
| Ingestion CLI, query service, fusion | **Go** | Concurrency, latency control, the production story |
| Data prep, evaluation, reference baselines | **Python** | ir_datasets, Pyserini, ranx live here |
| Model serving (embed, rerank) | **TEI containers** | Hugging Face text-embeddings-inference: batching and GPU handled for us; swappable later |

### Storage

| Store | Role | Notes |
|---|---|---|
| OpenSearch | BM25 | Postgres built-in FTS ranking is *not* BM25; don't substitute it. |
| Qdrant | Dense vectors (HNSW) | pgvector is added in Phase 3 as a comparison, not now. |
| Local files | Corpus, qrels, runs | `data/` and `runs/` are gitignored. |

## Query service contract

```
POST /search
{
  "query": "what is a ledger",
  "mode": "bm25 | dense | hybrid",
  "k": 10,
  "first_stage_depth": 100,   // per-retriever candidates fed into fusion
  "rrf_k": 60,
  "rerank_depth": 50          // 0 = no reranking
}

200 OK
{
  "hits": [{"id": "7187158", "score": 0.0312, "text": "..."}],
  "timings_ms": {"bm25": 8.1, "embed": 4.2, "dense": 3.9, "fusion": 0.1, "rerank": 41.7, "total": 55.3}
}
```

Per-stage timings are returned on every request from day one; Phase 4 depends on them.

A batch mode (`cmd/query -batch queries.tsv -out runs/x.trec`) writes TREC run files so the
exact same code path is evaluated offline and served online.

## Conventions

- **Run files**: TREC format `qid Q0 docid rank score tag`, named `runs/<subset>.<method>.<params>.trec`.
- **Qrels**: TREC format `qid 0 docid rel`.
- **Every experiment** gets one row in `docs/EXPERIMENTS.md` with the exact command that produced it.
- **Determinism**: subset building uses a fixed seed and writes a `manifest.json` (seed, counts, source dataset IDs).
- **Embedding queries** with bge-*-v1.5 use the prefix
  `Represent this sentence for searching relevant passages: ` — documents get no prefix.

## Evaluation design

- **MS MARCO dev/small** (6,980 queries, sparse labels, ~1 relevant per query) → MRR@10, Recall@100/1000.
- **TREC DL 2019 / 2020** (few queries, deep graded labels) → nDCG@10.
- **Subset caveat**: a random slice of the corpus would drop most queries' only relevant passage.
  The subset is built as: chosen queries' relevant passages + their BM25 top-100 (hard negatives) + random
  filler. Absolute numbers won't match the leaderboard; comparisons between methods remain valid.
- **Sanity gate**: our BM25 must reproduce the Pyserini reference within ±0.005 MRR@10 on the same
  data before any other experiment is trusted.

## Decisions (ADR-lite)

| # | Decision | Reason | Revisit in |
|---|---|---|---|
| 1 | MS MARCO v1 passage as primary corpus | 8.8M passages + public labels + published baselines | — |
| 2 | RRF (k=60) as default fusion, implemented in Go | Rank-based, no score calibration needed | Phase 1 (weighted-sum comparison) |
| 3 | TEI for model serving | Batching/GPU solved; focus stays on system design | Phase 4 |
| 4 | Qdrant first, pgvector later | Learn one engine well, then compare | Phase 3 |
| 5 | Kafka only from Phase 2 | Phase 1 is about correctness, not plumbing | Superseded by #6 |
| 6 | Phase 2 ingestion coordinates through a **Postgres job queue**, not Kafka | The corpus is finite batch work (~8.8K jobs of 1K passages), not a stream. A jobs table gives per-batch state, retries, a dead-letter status and progress in one queryable place, plus transactional enqueue. Building leases, fencing and graceful shutdown by hand is also a learning goal. | If ingestion becomes continuous (live updates), or after the optional Kafka comparison |

## Later-phase evolution

- **Phase 2**: `cmd/plan` splits the corpus into batch jobs on a Postgres job queue (`internal/jobs`);
  N `cmd/worker` replicas claim batches (`FOR UPDATE SKIP LOCKED` + leases + heartbeats), embed, and upsert
  keyed by passage ID. Fenced completion, retries with backoff, `failed` status as the dead-letter queue,
  graceful SIGTERM drain. Delivery is at-least-once; idempotent upserts make duplicates harmless.
- **Phase 3**: memory math first (8.8M × 384 × 4B ≈ 13.5 GB raw; × 768 ≈ 27 GB), then quantization and
  HNSW `m` / `ef` sweeps, then 2–3 shard layout.
- **Phase 4**: k6 load tests, reranker batching and depth tuning, caching, blue/green index swap for model upgrades.
