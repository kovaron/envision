package db

import (
	"database/sql"
	"fmt"
	"time"

	"go-github-tracker/internal/models"
)

// CreateRepository inserts a new repository and sets the ID
func (d *DB) CreateRepository(repo *models.Repository) error {
	result, err := d.Exec(
		"INSERT INTO repositories (repo_owner, repo_name, provider) VALUES (?, ?, ?)",
		repo.RepoOwner, repo.RepoName, repo.Provider,
	)
	if err != nil {
		return fmt.Errorf("failed to create repository: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	repo.ID = id
	return nil
}

// GetRepository fetches a repository by ID
func (d *DB) GetRepository(id int64) (*models.Repository, error) {
	repo := &models.Repository{}
	err := d.QueryRow(
		"SELECT id, repo_owner, repo_name, provider, last_fetched_at, last_synced_at, created_at FROM repositories WHERE id = ?",
		id,
	).Scan(&repo.ID, &repo.RepoOwner, &repo.RepoName, &repo.Provider, &repo.LastFetchedAt, &repo.LastSyncedAt, &repo.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("repository not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}
	return repo, nil
}

// ListRepositories returns all repositories
func (d *DB) ListRepositories() ([]models.Repository, error) {
	rows, err := d.Query("SELECT id, repo_owner, repo_name, provider, last_fetched_at, last_synced_at, created_at FROM repositories ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("failed to list repositories: %w", err)
	}
	defer rows.Close()

	var repos []models.Repository
	for rows.Next() {
		var repo models.Repository
		if err := rows.Scan(&repo.ID, &repo.RepoOwner, &repo.RepoName, &repo.Provider, &repo.LastFetchedAt, &repo.LastSyncedAt, &repo.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan repository: %w", err)
		}
		repos = append(repos, repo)
	}
	return repos, nil
}

// DeleteRepository removes a repository by ID
func (d *DB) DeleteRepository(id int64) error {
	_, err := d.Exec("DELETE FROM repositories WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete repository: %w", err)
	}
	return nil
}

// GetRepositoryByOwnerAndName fetches a repository by owner and name
func (d *DB) GetRepositoryByOwnerAndName(owner, name string) (*models.Repository, error) {
	repo := &models.Repository{}
	err := d.QueryRow(
		"SELECT id, repo_owner, repo_name, provider, last_fetched_at, last_synced_at, created_at FROM repositories WHERE repo_owner = ? AND repo_name = ?",
		owner, name,
	).Scan(&repo.ID, &repo.RepoOwner, &repo.RepoName, &repo.Provider, &repo.LastFetchedAt, &repo.LastSyncedAt, &repo.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil // Repository not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}
	return repo, nil
}

// UpdateRepositoryLastFetched updates the last_fetched_at timestamp for a repository
func (d *DB) UpdateRepositoryLastFetched(id int64, t time.Time) error {
	_, err := d.Exec(
		"UPDATE repositories SET last_fetched_at = ? WHERE id = ?",
		t, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update repository last_fetched_at: %w", err)
	}
	return nil
}

// UpdateRepository updates a repository's owner, name, and provider
func (d *DB) UpdateRepository(repo *models.Repository) error {
	_, err := d.Exec(
		"UPDATE repositories SET repo_owner = ?, repo_name = ?, provider = ? WHERE id = ?",
		repo.RepoOwner, repo.RepoName, repo.Provider, repo.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update repository: %w", err)
	}
	return nil
}

// UpdateRepositoryLastSynced updates the last_synced_at timestamp for a repository
func (d *DB) UpdateRepositoryLastSynced(id int64, t time.Time) error {
	_, err := d.Exec(
		"UPDATE repositories SET last_synced_at = ? WHERE id = ?",
		t, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update repository last_synced_at: %w", err)
	}
	return nil
}
