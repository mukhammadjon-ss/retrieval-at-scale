"""Score one or more TREC run files against TREC qrels.

Usage:
  python run_eval.py --qrels ../../data/subset/qrels.trec --run ../../runs/a.trec [--run ../../runs/b.trec ...]

With several runs, prints a ranx comparison table with significance tests.
"""
import argparse
from pathlib import Path

from ranx import Qrels, Run, compare, evaluate

METRICS = ["mrr@10", "recall@100", "recall@1000", "ndcg@10"]


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--qrels", required=True, type=Path)
    ap.add_argument("--run", required=True, type=Path, action="append")
    ap.add_argument("--metrics", nargs="+", default=METRICS)
    args = ap.parse_args()

    qrels = Qrels.from_file(str(args.qrels), kind="trec")
    runs = []
    for path in args.run:
        run = Run.from_file(str(path), kind="trec")
        run.name = path.stem
        runs.append(run)

    if len(runs) == 1:
        scores = evaluate(qrels, runs[0], args.metrics)
        for m in args.metrics:
            print(f"{m:>12}: {scores[m]:.4f}")
    else:
        print(compare(qrels=qrels, runs=runs, metrics=args.metrics, max_p=0.01))


if __name__ == "__main__":
    main()
