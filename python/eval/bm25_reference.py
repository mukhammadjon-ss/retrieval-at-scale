"""Reference BM25 baseline with Pyserini's prebuilt MS MARCO v1 passage index.  TODO(#4)

Why: this is the sanity gate. Your evaluation harness must reproduce Pyserini's published
BM25 MRR@10 on dev/small before any of your own runs are trusted.

CLI (the Makefile `bm25-reference` target calls it this way):
  python bm25_reference.py --out ../../runs/full.bm25-pyserini.k1_0.82-b_0.68.trec

Requirements:
  - BM25 with k1=0.82, b=0.68, top-1000 hits per query
  - Queries: the standard 6,980-query dev subset
  - Output: TREC run format (qid Q0 docid rank score tag)

Done when: run_eval.py reports MRR@10 within ±0.002 of Pyserini's published figure.

Hints: Pyserini `LuceneSearcher.from_prebuilt_index(...)`, `set_bm25`, `batch_search`,
`get_topics(...)`. Pyserini needs Java 21 on PATH.
"""


def main():
    raise NotImplementedError("TODO(#4): reproduce the Pyserini BM25 baseline")


if __name__ == "__main__":
    main()
