// Package retrieval defines the interfaces every first-stage retriever and
// reranker implements, so the query service can fan out without caring which
// engine is behind each one.
package retrieval

import (
	"context"

	"retrieval-at-scale/internal/fusion"
)

// Retriever returns the top-k passages for a query, best first.
// Implementations: OpenSearch BM25 (issue: BM25 in OpenSearch), Qdrant dense (issue: dense ingest).
type Retriever interface {
	Name() string
	Search(ctx context.Context, query string, k int) ([]fusion.Hit, error)
}

// Reranker rescores candidate passages for a query, returning them best first.
// Implementation: TEI /rerank with cross-encoder/ms-marco-MiniLM-L6-v2.
type Reranker interface {
	Rerank(ctx context.Context, query string, candidates []Passage) ([]fusion.Hit, error)
}

// Passage is a candidate with its text, needed for cross-encoder reranking.
type Passage struct {
	ID   string
	Text string
}
