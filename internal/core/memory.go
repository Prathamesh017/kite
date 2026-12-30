package core

import (
	"context"
	"time"
)

// MemoryScope identifies where a memory applies.
type MemoryScope string

const (
	MemoryScopeUser    MemoryScope = "user"    // Applies across projects and general chats.
	MemoryScopeProject MemoryScope = "project" // Applies to the current project.
)

// MemoryType describes the kind of information stored.
type MemoryType string

const (
	MemoryTypePreference MemoryType = "preference" // A user's preferred way of working.
	MemoryTypeFact       MemoryType = "fact"       // A known project fact.
	MemoryTypeDecision   MemoryType = "decision"   // A choice made for the project.
	MemoryTypeConvention MemoryType = "convention" // A practice the project follows.
)

// Memory is a piece of information retained across sessions.
type Memory struct {
	ID        int64
	Scope     MemoryScope
	Type      MemoryType
	Content   string
	Embedding Embedding
	CreatedAt time.Time
	UpdatedAt time.Time
}

// MemoryStore saves memories to their scope's storage.
type MemoryStore interface {
	MemorySearcher
	UserPreferences(ctx context.Context, limit int) ([]Memory, error)
	HandleMemoryDistribution(ctx context.Context, memories []Memory) error
	UpdateMemory(ctx context.Context, memory Memory) error
	DeleteMemory(ctx context.Context, scope MemoryScope, id int64) error
}

// MemoryMatch pairs a stored memory with its cosine similarity to a query.
type MemoryMatch struct {
	Memory     Memory
	Similarity float64
}

// MemorySearcher finds similar memories within one scope and embedding model.
type MemorySearcher interface {
	FindSimilarMemories(ctx context.Context, scope MemoryScope, query Embedding, limit int, minSimilarity float64) ([]MemoryMatch, error)
}
