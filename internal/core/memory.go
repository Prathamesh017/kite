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
	HandleMemoryDistribution(ctx context.Context, memories []Memory) error
}
