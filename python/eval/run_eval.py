"""Score one or more TREC run files against TREC qrels.  TODO(#3)

CLI:
  python run_eval.py --qrels ../../data/subset/qrels.trec --run ../../runs/a.trec [--run ../../runs/b.trec ...]

Behaviour:
  - One run: print MRR@10, Recall@100, Recall@1000, nDCG@10.
  - Several runs: print a side-by-side table with a significance test.

Formats:
  qrels: qid 0 docid rel
  run:   qid Q0 docid rank score tag

Done when: a "perfect" run built from the qrels scores MRR@10 = 1.0.

Hints: ranx (`Qrels`, `Run`, `evaluate`, `compare`) or pytrec_eval.
"""


def main():
    raise NotImplementedError("TODO(#3): evaluation harness")


if __name__ == "__main__":
    main()
