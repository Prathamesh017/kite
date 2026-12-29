package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"kite/internal/core"
)

var _ core.MemoryStore = (*Databases)(nil)

// HandleMemoryDistribution inserts each scope's memories in a single transaction.
func (dbs *Databases) HandleMemoryDistribution(ctx context.Context, memories []core.Memory) error {
	var user, project []core.Memory
	for _, memory := range memories {
		if memory.Content == "" || memory.Embedding.Model == "" || len(memory.Embedding.Values) == 0 {
			return fmt.Errorf("memory requires content and an embedding")
		}
		switch memory.Scope {
		case core.MemoryScopeUser:
			user = append(user, memory)
		case core.MemoryScopeProject:
			project = append(project, memory)
		default:
			return fmt.Errorf("unknown memory scope %q", memory.Scope)
		}
	}
	if len(project) > 0 && dbs.Project == nil {
		return fmt.Errorf("project memory database is not available")
	}
	if err := insertMemories(ctx, dbs.User, user); err != nil {
		return fmt.Errorf("insert user memories: %w", err)
	}
	if err := insertMemories(ctx, dbs.Project, project); err != nil {
		return fmt.Errorf("insert project memories: %w", err)
	}
	return nil
}

func insertMemories(ctx context.Context, db *sql.DB, memories []core.Memory) error {
	if len(memories) == 0 {
		return nil
	}
	if db == nil {
		return fmt.Errorf("memory database is not available")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO memories (scope, type, content, embedding, embedding_model) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, memory := range memories {
		// Store the vector as a JSON-encoded array in the BLOB column.
		vector, err := json.Marshal(memory.Embedding.Values)
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, memory.Scope, memory.Type, memory.Content, vector, memory.Embedding.Model); err != nil {
			return err
		}
	}
	return tx.Commit()
}
