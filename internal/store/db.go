package store

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// Open initializes the SQLite database, creating it and its parent directory
// if they don't exist. Runs migrations automatically.
func Open() (*sql.DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, ".config", "apichg")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, "apichg.db")

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite single-writer

	if err := runMigrations(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			return err
		}
	}
	return nil
}

// IsFirstLaunch returns true if the providers table is empty.
func IsFirstLaunch(db *sql.DB) bool {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM providers").Scan(&count); err != nil {
		return true
	}
	return count == 0
}

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS providers (
		id TEXT PRIMARY KEY,
		agent_id TEXT NOT NULL DEFAULT '',
		name TEXT NOT NULL,
		description TEXT DEFAULT '',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`,
	`CREATE TABLE IF NOT EXISTS agent_configs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		provider_id TEXT NOT NULL,
		agent_id TEXT NOT NULL,
		enabled INTEGER DEFAULT 1,
		api_key TEXT DEFAULT '',
		api_token TEXT DEFAULT '',
		base_url TEXT DEFAULT '',
		env_vars TEXT DEFAULT '{}',
		FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE CASCADE,
		UNIQUE(provider_id, agent_id)
	)`,
	`CREATE TABLE IF NOT EXISTS model_configs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		agent_config_id INTEGER NOT NULL,
		model_id TEXT NOT NULL,
		env_key TEXT DEFAULT '',
		alias TEXT DEFAULT '',
		enabled INTEGER DEFAULT 1,
		is_default INTEGER DEFAULT 0,
		max_tokens INTEGER DEFAULT 0,
		temperature REAL DEFAULT 0.0,
		FOREIGN KEY (agent_config_id) REFERENCES agent_configs(id) ON DELETE CASCADE
	)`,
	`CREATE TABLE IF NOT EXISTS current_provider (
		agent_id TEXT PRIMARY KEY,
		provider_id TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (provider_id) REFERENCES providers(id) ON DELETE SET NULL
	)`,
	`PRAGMA foreign_keys = ON`,
	`PRAGMA journal_mode = WAL`,
}

