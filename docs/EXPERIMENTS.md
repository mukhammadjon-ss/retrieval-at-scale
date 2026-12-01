# Experiments log

Every row must include the command that produced it. Runs live in `runs/` (gitignored).

## Phase 1 — evaluation subset

Subset: `TBD` (see `data/subset/manifest.json`)

| # | Run | MRR@10 | R@100 | R@1000 | nDCG@10 (DL19) | p50 ms | Command |
|---|---|---|---|---|---|---|---|
| 1 | BM25 — Pyserini reference (k1=0.82, b=0.68) | | | | | | |
| 2 | BM25 — OpenSearch (ours) | | | | | | |
| 3 | Dense — bge-small-en-v1.5 | | | | | | |
| 4 | Dense — bge-small, **no query prefix** (ablation) | | | | | | |
| 5 | Dense — bge-base-en-v1.5 | | | | | | |
| 6 | Hybrid RRF k=60 | | | | | | |
| 7 | Hybrid + rerank top-50 (MiniLM-L6) | | | | | | |
| 8 | Hybrid + rerank top-200 (MiniLM-L6) | | | | | | |
| 9 | Hybrid + rerank top-50 (MiniLM-L12) | | | | | | |

### RRF sweep

| rrf_k | first_stage_depth | MRR@10 | R@100 |
|---|---|---|---|
| | | | |

## Findings

- _Write one sentence per surprising result here. These become the blog post._
