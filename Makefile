.PHONY: test test-jobs vet subset bm25-reference issues issues-dry-run

test:
	go test ./...

JOBS_TEST_DSN ?= postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable

# Integration tests for internal/jobs (job queue spec). Needs Postgres.
test-jobs:
	docker compose up -d --wait postgres
	JOBS_TEST_DSN='$(JOBS_TEST_DSN)' go test -tags integration -race -count=1 ./internal/jobs/...

vet:
	go vet ./...

subset:
	cd python/eval && python build_subset.py --queries 1000 --target-size 200000 --seed 42 --out ../../data/subset

bm25-reference:
	cd python/eval && python bm25_reference.py --out ../../runs/full.bm25-pyserini.k1_0.82-b_0.68.trec

REPO ?= mukhammadjon-ss/retrieval-at-scale

issues-dry-run:
	python3 scripts/create_issues.py --repo $(REPO) --dry-run

issues:
	python3 scripts/create_issues.py --repo $(REPO)
