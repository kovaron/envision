package db

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// DB wraps sql.DB for testability
type DB struct {
	*sql.DB
}

// New creates a new database connection
func New(dataSourceName string) (*DB, error) {
	sqlDB, err := sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}
	return &DB{sqlDB}, nil
}

// NewInMemory creates an in-memory database for testing
func NewInMemory() (*DB, error) {
	return New(":memory:")
}

// Migrate creates all database tables
func (d *DB) Migrate() error {
	// Enable foreign keys
	if _, err := d.Exec("PRAGMA foreign_keys = ON"); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	migrations := []string{
		// Users table
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			email TEXT,
			role TEXT NOT NULL DEFAULT 'viewer',
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email) WHERE email IS NOT NULL`,
		// Sessions table
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at DATETIME NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS repositories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_owner TEXT NOT NULL,
			repo_name TEXT NOT NULL,
			provider TEXT NOT NULL DEFAULT 'github',
			last_fetched_at DATETIME,
			last_synced_at DATETIME,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(repo_owner, repo_name)
		)`,
		`CREATE TABLE IF NOT EXISTS environments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repository_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			display_order INTEGER DEFAULT 0,
			auth_type TEXT NOT NULL DEFAULT 'none',
			auth_user TEXT DEFAULT '',
			auth_pass TEXT DEFAULT '',
			FOREIGN KEY (repository_id) REFERENCES repositories(id) ON DELETE CASCADE,
			UNIQUE(repository_id, name)
		)`,
		`CREATE TABLE IF NOT EXISTS apps (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repository_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (repository_id) REFERENCES repositories(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS app_environments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			app_id INTEGER NOT NULL,
			environment_id INTEGER NOT NULL,
			version_url TEXT NOT NULL,
			json_path TEXT NOT NULL,
			FOREIGN KEY (app_id) REFERENCES apps(id) ON DELETE CASCADE,
			FOREIGN KEY (environment_id) REFERENCES environments(id) ON DELETE CASCADE,
			UNIQUE (app_id, environment_id)
		)`,
		`CREATE TABLE IF NOT EXISTS deployment_events (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			app_environment_id INTEGER NOT NULL,
			sha TEXT NOT NULL,
			detected_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			detection_method TEXT NOT NULL CHECK (detection_method IN ('poll', 'manual', 'webhook')),
			FOREIGN KEY (app_environment_id) REFERENCES app_environments(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_deployment_events_detected_at ON deployment_events(detected_at DESC)`,
		`CREATE TABLE IF NOT EXISTS commits (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_id INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
			sha TEXT NOT NULL,
			message TEXT NOT NULL,
			author_name TEXT NOT NULL,
			author_login TEXT DEFAULT '',
			author_avatar_url TEXT DEFAULT '',
			author_date DATETIME NOT NULL,
			html_url TEXT,
			fetched_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(repo_id, sha)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_commits_repo_date ON commits(repo_id, author_date DESC)`,
		`CREATE TABLE IF NOT EXISTS tags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_id INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			sha TEXT NOT NULL,
			tag_type TEXT DEFAULT 'lightweight',
			tagger_name TEXT,
			tagger_date DATETIME,
			html_url TEXT,
			UNIQUE(repo_id, name)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_tags_repo ON tags(repo_id)`,
		`CREATE TABLE IF NOT EXISTS issue_patterns (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			repo_id INTEGER NOT NULL REFERENCES repositories(id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			regex_pattern TEXT NOT NULL,
			base_url TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS commit_issues (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			commit_id INTEGER NOT NULL REFERENCES commits(id) ON DELETE CASCADE,
			issue_key TEXT NOT NULL,
			issue_url TEXT NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_commit_issues_commit ON commit_issues(commit_id)`,
		// Integrations table (global provider configurations)
		`CREATE TABLE IF NOT EXISTS integrations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			provider_type TEXT NOT NULL CHECK (provider_type IN ('github', 'gitlab', 'jira')),
			name TEXT NOT NULL,
			base_url TEXT DEFAULT '',
			encrypted_token TEXT NOT NULL,
			is_active INTEGER NOT NULL DEFAULT 1,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			updated_at DATETIME,
			UNIQUE(provider_type)
		)`,
	}

	// Add email column if it doesn't exist (for existing databases)
	_, _ = d.Exec(`ALTER TABLE users ADD COLUMN email TEXT`)

	// Add author_login and author_avatar_url columns to commits (for existing databases)
	_, _ = d.Exec(`ALTER TABLE commits ADD COLUMN author_login TEXT DEFAULT ''`)
	_, _ = d.Exec(`ALTER TABLE commits ADD COLUMN author_avatar_url TEXT DEFAULT ''`)

	for _, m := range migrations {
		if _, err := d.Exec(m); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}

	return nil
}
