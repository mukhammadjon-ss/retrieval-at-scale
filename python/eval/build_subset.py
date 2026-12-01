"""Build a deterministic MS MARCO evaluation subset where metrics stay meaningful.

A random slice of the 8.8M corpus would drop most queries' only relevant passage.
Instead the subset contains, for N sampled dev/small queries:
  1. all their relevant passages (qrels),
  2. their top-`hard_negatives` passages from the official BM25 top-1000 (hard negatives),
  3. random filler passages until `target_size` is reached.

Outputs (in --out):
  corpus.jsonl   {"id": ..., "text": ...} per line
  queries.tsv    qid \t text
  qrels.trec     qid 0 docid rel
  manifest.json  parameters + counts, for reproducibility

Usage:
  python build_subset.py --queries 1000 --target-size 200000 --seed 42 --out ../../data/subset
"""
import argparse
import json
import random
from collections import defaultdict
from pathlib import Path

import ir_datasets

CORPUS_ID = "msmarco-passage"
DEV_ID = "msmarco-passage/dev/small"  # 6,980 queries; scoreddocs = official BM25 top-1000


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--queries", type=int, default=1000)
    ap.add_argument("--target-size", type=int, default=200_000)
    ap.add_argument("--hard-negatives", type=int, default=100)
    ap.add_argument("--seed", type=int, default=42)
    ap.add_argument("--out", type=Path, default=Path("../../data/subset"))
    args = ap.parse_args()

    rng = random.Random(args.seed)
    dev = ir_datasets.load(DEV_ID)
    corpus = ir_datasets.load(CORPUS_ID)

    # 1. Sample queries that have at least one judged relevant passage.
    qrels = defaultdict(dict)
    for q in dev.qrels_iter():
        if q.relevance > 0:
            qrels[q.query_id][q.doc_id] = q.relevance
    all_queries = {q.query_id: q.text for q in dev.queries_iter() if q.query_id in qrels}
    qids = sorted(all_queries)
    rng.shuffle(qids)
    chosen = set(qids[: args.queries])

    doc_ids = set()
    for qid in chosen:
        doc_ids.update(qrels[qid])
    n_relevant = len(doc_ids)

    # 2. Hard negatives: top-k of the official BM25 ranking for each chosen query.
    #    scoreddocs come grouped per query; keep the best-scored k for each.
    per_query = defaultdict(list)
    for sd in dev.scoreddocs_iter():
        if sd.query_id in chosen:
            per_query[sd.query_id].append((sd.score, sd.doc_id))
    for scored in per_query.values():
        scored.sort(reverse=True)
        doc_ids.update(d for _, d in scored[: args.hard_negatives])
    n_hard = len(doc_ids) - n_relevant

    # 3. Random filler. MS MARCO passage IDs are the integers 0..N-1 as strings.
    total = corpus.docs_count()
    while len(doc_ids) < args.target_size:
        doc_ids.add(str(rng.randrange(total)))
    n_random = len(doc_ids) - n_relevant - n_hard

    # Write outputs in sorted order so runs with the same seed are byte-identical.
    args.out.mkdir(parents=True, exist_ok=True)
    store = corpus.docs_store()
    ordered = sorted(doc_ids, key=int)
    with open(args.out / "corpus.jsonl", "w", encoding="utf-8") as f:
        for start in range(0, len(ordered), 10_000):
            batch = store.get_many(ordered[start : start + 10_000])
            for did in ordered[start : start + 10_000]:
                f.write(json.dumps({"id": did, "text": batch[did].text}, ensure_ascii=False) + "\n")

    with open(args.out / "queries.tsv", "w", encoding="utf-8") as f:
        for qid in sorted(chosen, key=int):
            f.write(f"{qid}\t{all_queries[qid]}\n")

    with open(args.out / "qrels.trec", "w", encoding="utf-8") as f:
        for qid in sorted(chosen, key=int):
            for did, rel in sorted(qrels[qid].items(), key=lambda x: int(x[0])):
                f.write(f"{qid} 0 {did} {rel}\n")

    manifest = {
        "source": {"corpus": CORPUS_ID, "queries": DEV_ID},
        "seed": args.seed,
        "queries": len(chosen),
        "passages": len(doc_ids),
        "relevant_passages": n_relevant,
        "hard_negative_passages": n_hard,
        "random_passages": n_random,
        "hard_negatives_per_query": args.hard_negatives,
    }
    (args.out / "manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps(manifest, indent=2))


if __name__ == "__main__":
    main()
