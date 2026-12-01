"""Build a deterministic MS MARCO evaluation subset where metrics stay meaningful.  TODO(#5)

Why: a random slice of the 8.8M corpus would drop most queries' only relevant passage,
so metrics computed on it would be meaningless.

Approach (see docs/ARCHITECTURE.md → Evaluation design):
  For N sampled queries from `msmarco-passage/dev/small` (fixed seed), the subset contains
  1. all their relevant passages (qrels),
  2. their BM25 top-k passages as hard negatives,
  3. random filler passages until the target size is reached.

CLI (the Makefile `subset` target calls it this way):
  python build_subset.py --queries 1000 --target-size 200000 --seed 42 --out ../../data/subset

Outputs (in --out):
  corpus.jsonl   {"id": ..., "text": ...} per line
  queries.tsv    qid <TAB> text
  qrels.trec     qid 0 docid rel
  manifest.json  parameters + counts, for reproducibility

Done when: two runs with the same seed produce byte-identical files.

Hints: ir_datasets (`ir_datasets.load(...)`, `.queries_iter()`, `.qrels_iter()`,
`.scoreddocs_iter()`, `.docs_store().get_many(...)`).
"""


def main():
    raise NotImplementedError("TODO(#5): build the evaluation subset")


if __name__ == "__main__":
    main()
