package sqlite

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

// InitDB opens the current project's memory database.
func InitDB() (*sql.DB, error) {
	wd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get working directory: %w", err)
	}
	return openMemoryDB(filepath.Join(wd, ".kite", "memory.db"))
}

// InitUserDB opens the user-level database shared across Kite projects.
func InitUserDB() (*sql.DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	return openMemoryDB(filepath.Join(home, ".kite", "memory.db"))
}

func openMemoryDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("open memory database: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to memory database: %w", err)
	}
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS memories (
			id INTEGER PRIMARY KEY,
			scope TEXT NOT NULL,
			type TEXT NOT NULL,
			content TEXT NOT NULL,
			embedding BLOB,
			embedding_model TEXT,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
	`); err != nil {
		db.Close()
		return nil, fmt.Errorf("create memories table: %w", err)
	}
	return db, nil
}

// Databases holds the user and current project connections.
// Project is nil when Kite starts in the home directory.
type Databases struct {
	User    *sql.DB
	Project *sql.DB
}

// InitDatabases opens the databases for this Kite session.
func InitDatabases() (*Databases, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("find working directory: %w", err)
	}
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find home directory: %w", err)
	}
	userDB, err := InitUserDB()
	if err != nil {
		return nil, err
	}
	dbs := &Databases{User: userDB}
	if filepath.Clean(workingDir) != filepath.Clean(homeDir) {
		dbs.Project, err = InitDB()
		if err != nil {
			dbs.Close()
			return nil, err
		}
	}
	return dbs, nil
}

// Close closes all open database connections.
func (dbs *Databases) Close() error {
	var projectErr error
	if dbs.Project != nil {
		projectErr = dbs.Project.Close()
	}
	return errors.Join(projectErr, dbs.User.Close())
}
