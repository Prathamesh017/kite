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

// UpdateMemory replaces the content and embedding of a memory in its scope.
func (dbs *Databases) UpdateMemory(ctx context.Context, memory core.Memory) error {
	db, err := dbs.memoryDB(memory.Scope)
	if err != nil {
		return err
	}
	if memory.Content == "" || memory.Embedding.Model == "" || len(memory.Embedding.Values) == 0 {
		return fmt.Errorf("memory requires content and an embedding")
	}
	vector, err := json.Marshal(memory.Embedding.Values)
	if err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, `
		UPDATE memories SET content = ?, embedding = ?, embedding_model = ?, updated_at = CURRENT_TIMESTAMP
		WHERE id = ? AND scope = ?`, memory.Content, vector, memory.Embedding.Model, memory.ID, memory.Scope)
	if err != nil {
		return err
	}
	return requireMemoryRow(result)
}

// DeleteMemory removes a memory by scope and ID.
func (dbs *Databases) DeleteMemory(ctx context.Context, scope core.MemoryScope, id int64) error {
	db, err := dbs.memoryDB(scope)
	if err != nil {
		return err
	}
	result, err := db.ExecContext(ctx, "DELETE FROM memories WHERE id = ? AND scope = ?", id, scope)
	if err != nil {
		return err
	}
	return requireMemoryRow(result)
}

func (dbs *Databases) memoryDB(scope core.MemoryScope) (*sql.DB, error) {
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
		return nil, fmt.Errorf("memory database is not available for scope %q", scope)
	}
	return db, nil
}

func requireMemoryRow(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return fmt.Errorf("memory not found")
	}
	return nil
}

// UserPreferences returns recent user preferences without requiring a similarity match.
func (dbs *Databases) UserPreferences(ctx context.Context, limit int) ([]core.Memory, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("preference limit must be positive")
	}
	db, err := dbs.memoryDB(core.MemoryScopeUser)
	if err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `
		SELECT id, scope, type, content, created_at, updated_at FROM memories
		WHERE scope = ? AND type = ? ORDER BY updated_at DESC, id DESC LIMIT ?
	`, core.MemoryScopeUser, core.MemoryTypePreference, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var preferences []core.Memory
	for rows.Next() {
		var memory core.Memory
		if err := rows.Scan(&memory.ID, &memory.Scope, &memory.Type, &memory.Content, &memory.CreatedAt, &memory.UpdatedAt); err != nil {
			return nil, err
		}
		preferences = append(preferences, memory)
	}
	return preferences, rows.Err()
}
