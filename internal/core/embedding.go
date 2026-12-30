package core

import "context"

// Embedding identifies the model and the vector it produced.
type Embedding struct {
	Model  string
	Values []float64
}

// Embedder converts text into a vector for similarity comparisons.
type Embedder interface {
	Embed(ctx context.Context, text string) (Embedding, error)
}

// embedText retries transient embedding API failures.
func (a *Agent) embedText(ctx context.Context, text string) (Embedding, error) {
	return retryRequest(ctx, func() (Embedding, error) {
		return a.embedder.Embed(ctx, text)
	})
}
