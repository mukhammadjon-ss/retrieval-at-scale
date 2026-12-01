"""Reference BM25 baseline with Pyserini's prebuilt MS MARCO v1 passage index.

This is the sanity gate: our harness must reproduce Pyserini's published MRR@10
before any of our own runs are trusted. Requires Java 21 (Pyserini uses Lucene).

Usage:
  python bm25_reference.py --out ../../runs/full.bm25-pyserini.k1_0.82-b_0.68.trec
  python run_eval.py --qrels <dev/small qrels in TREC format> --run <that file>
"""
import argparse
from pathlib import Path

from pyserini.search import get_topics
from pyserini.search.lucene import LuceneSearcher


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True, type=Path)
    ap.add_argument("--k1", type=float, default=0.82)
    ap.add_argument("--b", type=float, default=0.68)
    ap.add_argument("--hits", type=int, default=1000)
    ap.add_argument("--threads", type=int, default=8)
    args = ap.parse_args()

    searcher = LuceneSearcher.from_prebuilt_index("msmarco-v1-passage")
    searcher.set_bm25(args.k1, args.b)
    topics = get_topics("msmarco-passage-dev-subset")  # the standard 6,980 queries

    qids = [str(q) for q in topics]
    texts = [topics[q]["title"] for q in topics]
    results = searcher.batch_search(texts, qids, k=args.hits, threads=args.threads)

    args.out.parent.mkdir(parents=True, exist_ok=True)
    tag = f"bm25-k1_{args.k1}-b_{args.b}"
    with open(args.out, "w") as f:
        for qid in qids:
            for rank, hit in enumerate(results[qid], start=1):
                f.write(f"{qid} Q0 {hit.docid} {rank} {hit.score:.6f} {tag}\n")
    print(f"wrote {args.out}")


if __name__ == "__main__":
    main()
