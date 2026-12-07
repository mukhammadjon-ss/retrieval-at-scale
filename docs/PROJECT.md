# Project charter

## Why this project exists

I have supported production RAG and reranking systems, but never built one from scratch.
This project closes that gap: build hybrid retrieval myself, measure every decision against
labeled data, and scale it to 10M+ passages, so that I can explain and defend each trade-off
from my own numbers rather than from blog posts.

## Objectives

### Learning objectives

1. **Build retrieval from first principles**: BM25, dense retrieval, fusion, and cross-encoder
   reranking, each implemented and evaluated by me.
2. **Evaluate rigorously**: reproduce a published baseline, build a sound evaluation subset,
   use standard metrics (MRR@10, Recall@k, nDCG@10), and test whether differences are significant.
3. **Understand scale**: what actually changes between 100K and 10M passages: memory,
   index build time, ingestion throughput, query latency, and cost.
4. **Design AI systems end to end**: ingestion pipeline, index, serving, observability, and
   model upgrades without downtime, with each design decision written down and justified.

### Career objectives

5. **Portfolio evidence** for AI engineer / forward-deployed engineer roles: a public repo where
   claims are backed by reproducible numbers.
6. **Interview material**: concrete trade-off stories ("reranking top-50 vs top-200 costs X ms for Y quality").
7. **Practice for certifications**: model serving, quantization and GPU trade-offs overlap with NCP-GENL.

## End product

When the project is complete, the repository contains:

| Deliverable | Description |
|---|---|
| **Search service** | A Go service exposing `POST /search` (bm25 / dense / hybrid, optional reranking) with per-stage timings, deployable with one `docker compose up`. |
| **Ingestion pipeline** | Postgres job-queue-based, resumable, idempotent pipeline (N worker replicas) that loads 8.8M+ passages, with documented throughput and cost. |
| **Evaluation suite** | Reproducible evaluation: subset builder, run files, metrics, significance tests, and a reference baseline gate. |
| **Results report** | `docs/EXPERIMENTS.md` + README summary: quality table, scale table (1M / 5M / 8.8M+), latency under load, and the key charts (recall vs latency, quality vs rerank depth, memory vs quantization). |
| **Design record** | `docs/ARCHITECTURE.md` with every major decision, its reason, and what the data later showed. |
| **Write-ups** | At least two blog posts, each built around one surprising finding. |
| **Optional extension** | Multilingual retrieval (Uzbek / Russian) and LLM answer generation with citations. |

## Success criteria

Targets are initial; revisit them once the Phase 1 baselines are measured, and record any changes here.

| # | Criterion | Target |
|---|---|---|
| 1 | Baseline reproduction | Own harness reproduces Pyserini BM25 MRR@10 on dev/small within ±0.002 |
| 2 | Quality gain | Hybrid + rerank clearly beats BM25 on MRR@10 and nDCG@10, with a significance test |
| 3 | Scale | Full MS MARCO corpus (8.8M passages) ingested and searchable; stretch: >10M |
| 4 | Ingestion robustness | Pipeline survives a kill mid-run and resumes with zero duplicates or gaps |
| 5 | Latency | p99 end-to-end (hybrid + rerank) under a target set after Phase 1 measurements, at a defined concurrency |
| 6 | Cost | Cost to embed and index the full corpus measured and reported per 1M passages |
| 7 | Reproducibility | Every number in the README can be regenerated from a documented command |
| 8 | Communication | A stranger understands the results in 2 minutes from the README |

## Non-goals

To protect scope (especially during certification prep), this project deliberately does **not**:

- Train or fine-tune embedding or reranking models (off-the-shelf models only; fine-tuning may be a later, separate project)
- Build a polished UI (a minimal demo page at most)
- Chase leaderboard state-of-the-art; the goal is understanding trade-offs, not topping MS MARCO
- Support multi-tenant production concerns (auth, billing, per-tenant isolation)
- Optimize for a specific cloud vendor; local Docker + rented GPUs by the hour

## Constraints

- Built alongside certification prep (CCDV-P in December, NCP-GENL in January): work in small, self-contained steps.
- Budget: rented GPUs only when needed; record GPU hours and cost per experiment.
- MS MARCO is for non-commercial research use; data is never committed to the repo.

## Timeline (rough)

| Milestone | Scope | Target |
|---|---|---|
| M1–M4 | Phase 1: correctness on the evaluation subset | ~4–6 weeks of part-time work |
| Phase 2 | Ingestion at scale | after Phase 1 |
| Phase 3 | Index at scale | after Phase 2 |
| Phase 4 | Serving under load | after Phase 3 |
| Phase 5 | Extensions | optional |
