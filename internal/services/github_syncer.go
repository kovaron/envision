package services

import (
	"context"
	"fmt"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

// MockCommit represents a commit from the GitHub API
type MockCommit struct {
	SHA     string
	Author  string
	Message string
}

// GitHubCommitClient interface for fetching commits (allows mocking)
type GitHubCommitClient interface {
	ListCommits(ctx context.Context, owner, repo string, limit int) ([]MockCommit, error)
}

// GitHubSyncer syncs commits from GitHub to local database
type GitHubSyncer struct {
	db     *db.DB
	client GitHubCommitClient
}

// NewGitHubSyncer creates a new syncer
func NewGitHubSyncer(database *db.DB, client GitHubCommitClient) *GitHubSyncer {
	return &GitHubSyncer{
		db:     database,
		client: client,
	}
}

// SyncCommits fetches commits from GitHub and stores them in the database
func (s *GitHubSyncer) SyncCommits(ctx context.Context, repoID int64, limit int) (int, error) {
	// Get repository info
	repo, err := s.db.GetRepository(repoID)
	if err != nil {
		return 0, fmt.Errorf("failed to get repository: %w", err)
	}

	// Fetch commits from GitHub
	commits, err := s.client.ListCommits(ctx, repo.RepoOwner, repo.RepoName, limit)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch commits from GitHub: %w", err)
	}

	// Store commits
	count := 0
	for _, c := range commits {
		commit := &models.Commit{
			RepoID:     repoID,
			SHA:        c.SHA,
			AuthorName: c.Author,
			Message:    c.Message,
		}
		if err := s.db.UpsertCommit(commit); err != nil {
			return count, fmt.Errorf("failed to upsert commit: %w", err)
		}
		count++
	}

	// Update last synced timestamp
	if _, err := s.db.Exec("UPDATE repositories SET last_synced_at = CURRENT_TIMESTAMP WHERE id = ?", repoID); err != nil {
		return count, fmt.Errorf("failed to update last_synced_at: %w", err)
	}

	return count, nil
}
