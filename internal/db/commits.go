package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateCommit creates a new commit in the database
func (d *DB) CreateCommit(commit *models.Commit) error {
	result, err := d.Exec(
		`INSERT INTO commits (repo_id, sha, message, author_name, author_login, author_avatar_url, author_date, html_url)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		commit.RepoID, commit.SHA, commit.Message, commit.AuthorName, commit.AuthorLogin, commit.AuthorAvatarURL, commit.AuthorDate, commit.HTMLURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create commit: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	commit.ID = id
	return nil
}

// GetCommit retrieves a commit by repository ID and SHA
func (d *DB) GetCommit(repoID int64, sha string) (*models.Commit, error) {
	commit := &models.Commit{}
	err := d.QueryRow(
		`SELECT id, repo_id, sha, message, author_name, author_login, author_avatar_url, author_date, html_url, fetched_at
		 FROM commits
		 WHERE repo_id = ? AND sha = ?`,
		repoID, sha,
	).Scan(&commit.ID, &commit.RepoID, &commit.SHA, &commit.Message, &commit.AuthorName, &commit.AuthorLogin, &commit.AuthorAvatarURL, &commit.AuthorDate, &commit.HTMLURL, &commit.FetchedAt)

	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get commit: %w", err)
	}
	return commit, nil
}

// ListCommits returns commits for a repository with limit and offset
func (d *DB) ListCommits(repoID int64, limit, offset int) ([]*models.Commit, error) {
	rows, err := d.Query(
		`SELECT id, repo_id, sha, message, author_name, author_login, author_avatar_url, author_date, html_url, fetched_at
		 FROM commits
		 WHERE repo_id = ?
		 ORDER BY author_date DESC
		 LIMIT ? OFFSET ?`,
		repoID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list commits: %w", err)
	}
	defer rows.Close()

	var commits []*models.Commit
	for rows.Next() {
		commit := &models.Commit{}
		if err := rows.Scan(&commit.ID, &commit.RepoID, &commit.SHA, &commit.Message, &commit.AuthorName, &commit.AuthorLogin, &commit.AuthorAvatarURL, &commit.AuthorDate, &commit.HTMLURL, &commit.FetchedAt); err != nil {
			return nil, fmt.Errorf("failed to scan commit: %w", err)
		}
		commits = append(commits, commit)
	}
	return commits, nil
}

// GetCommitBySHAPrefix retrieves a commit by SHA prefix (for matching short SHAs)
func (d *DB) GetCommitBySHAPrefix(repoID int64, shaPrefix string) (*models.Commit, error) {
	if shaPrefix == "" {
		return nil, nil
	}
	commit := &models.Commit{}
	err := d.QueryRow(
		`SELECT id, repo_id, sha, message, author_name, author_login, author_avatar_url, author_date, html_url, fetched_at
		 FROM commits
		 WHERE repo_id = ? AND sha LIKE ?
		 ORDER BY author_date DESC
		 LIMIT 1`,
		repoID, shaPrefix+"%",
	).Scan(&commit.ID, &commit.RepoID, &commit.SHA, &commit.Message, &commit.AuthorName, &commit.AuthorLogin, &commit.AuthorAvatarURL, &commit.AuthorDate, &commit.HTMLURL, &commit.FetchedAt)

	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get commit by SHA prefix: %w", err)
	}
	return commit, nil
}

// UpsertCommit inserts a commit or replaces it if SHA already exists (INSERT OR REPLACE)
func (d *DB) UpsertCommit(commit *models.Commit) error {
	result, err := d.Exec(
		`INSERT INTO commits (repo_id, sha, message, author_name, author_login, author_avatar_url, author_date, html_url)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(repo_id, sha) DO UPDATE SET
		   message = excluded.message,
		   author_name = excluded.author_name,
		   author_login = excluded.author_login,
		   author_avatar_url = excluded.author_avatar_url,
		   author_date = excluded.author_date,
		   html_url = excluded.html_url,
		   fetched_at = CURRENT_TIMESTAMP`,
		commit.RepoID, commit.SHA, commit.Message, commit.AuthorName, commit.AuthorLogin, commit.AuthorAvatarURL, commit.AuthorDate, commit.HTMLURL,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert commit: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	commit.ID = id
	return nil
}
