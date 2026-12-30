package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"sort"

	"kite/internal/core"
)

var _ core.MemorySearcher = (*Databases)(nil)

// FindSimilarMemories ranks memories from one scope using cosine similarity.
// Only vectors from the same model and with the same dimensions are compared.
func (dbs *Databases) FindSimilarMemories(ctx context.Context, scope core.MemoryScope, query core.Embedding, limit int, minSimilarity float64) ([]core.MemoryMatch, error) {
	if query.Model == "" || !validVector(query.Values) {
		return nil, fmt.Errorf("query requires a model and a finite, nonzero vector")
	}
	if limit <= 0 || math.IsNaN(minSimilarity) || minSimilarity < -1 || minSimilarity > 1 {
		return nil, fmt.Errorf("invalid similarity limit or threshold")
	}
	var db *sql.DB
	switch scope {
	case core.MemoryScopeUser:
		db = dbs.User
	case core.MemoryScopeProject:
		db = dbs.Project
	default:
		return nil, fmt.Errorf("unknown memory scope %q", scope)
	}
	if db == nil {
		return nil, fmt.Errorf("database is not available for scope %q", scope)
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, scope, type, content, embedding, embedding_model, created_at, updated_at
		FROM memories
		WHERE scope = ? AND embedding_model = ? AND embedding IS NOT NULL
	`, scope, query.Model)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []core.MemoryMatch
	for rows.Next() {
		var memory core.Memory
		var vector []byte
		if err := rows.Scan(&memory.ID, &memory.Scope, &memory.Type, &memory.Content, &vector,
			&memory.Embedding.Model, &memory.CreatedAt, &memory.UpdatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(vector, &memory.Embedding.Values); err != nil {
			return nil, fmt.Errorf("decode embedding for memory %d: %w", memory.ID, err)
		}
		if len(memory.Embedding.Values) != len(query.Values) || !validVector(memory.Embedding.Values) {
			continue
		}
		score := cosineSimilarity(query.Values, memory.Embedding.Values)
		if score >= minSimilarity {
			matches = append(matches, core.MemoryMatch{Memory: memory, Similarity: score})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Similarity == matches[j].Similarity {
			return matches[i].Memory.ID < matches[j].Memory.ID
		}
		return matches[i].Similarity > matches[j].Similarity
	})
	if len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

func validVector(values []float64) bool {
	var norm float64
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
		norm = math.Hypot(norm, value)
	}
	return norm > 0 && !math.IsInf(norm, 0)
}

func cosineSimilarity(a, b []float64) float64 {
	var normA, normB float64
	for i := range a {
		normA = math.Hypot(normA, a[i])
		normB = math.Hypot(normB, b[i])
	}
	var score float64
	for i := range a {
		score += (a[i] / normA) * (b[i] / normB)
	}
	return math.Max(-1, math.Min(1, score))
}
