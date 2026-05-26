package services

import (
	"context"
	"testing"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

// MockGitHubClient for testing without real API calls
type MockGitHubClient struct {
	Commits []MockCommit
	Error   error
}

// MockCommit is defined in github_syncer.go

func (m *MockGitHubClient) ListCommits(ctx context.Context, owner, repo string, limit int) ([]MockCommit, error) {
	if m.Error != nil {
		return nil, m.Error
	}
	if limit > len(m.Commits) {
		return m.Commits, nil
	}
	return m.Commits[:limit], nil
}

func TestSyncCommits(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{RepoOwner: "golang", RepoName: "go", Provider: "github"}
	database.CreateRepository(repo)

	mockClient := &MockGitHubClient{
		Commits: []MockCommit{
			{SHA: "sha1", Author: "Alice", Message: "First commit"},
			{SHA: "sha2", Author: "Bob", Message: "Second commit"},
			{SHA: "sha3", Author: "Charlie", Message: "Third commit"},
		},
	}

	syncer := NewGitHubSyncer(database, mockClient)

	count, err := syncer.SyncCommits(context.Background(), repo.ID, 50)
	if err != nil {
		t.Fatalf("SyncCommits failed: %v", err)
	}

	if count != 3 {
		t.Errorf("expected 3 commits synced, got %d", count)
	}

	// Verify commits in database
	commits, _ := database.ListCommits(repo.ID, 10, 0)
	if len(commits) != 3 {
		t.Errorf("expected 3 commits in db, got %d", len(commits))
	}
}

func TestSyncCommits_SkipExisting(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{RepoOwner: "golang", RepoName: "go", Provider: "github"}
	database.CreateRepository(repo)

	// Pre-insert a commit
	database.UpsertCommit(&models.Commit{
		RepoID:     repo.ID,
		SHA:        "sha1",
		AuthorName: "Alice",
		Message:    "First commit",
	})

	mockClient := &MockGitHubClient{
		Commits: []MockCommit{
			{SHA: "sha1", Author: "Alice", Message: "First commit"},
			{SHA: "sha2", Author: "Bob", Message: "Second commit"},
		},
	}

	syncer := NewGitHubSyncer(database, mockClient)

	count, err := syncer.SyncCommits(context.Background(), repo.ID, 50)
	if err != nil {
		t.Fatalf("SyncCommits failed: %v", err)
	}

	// Should still process all (upsert handles duplicates)
	if count != 2 {
		t.Errorf("expected 2 commits processed, got %d", count)
	}

	commits, _ := database.ListCommits(repo.ID, 10, 0)
	if len(commits) != 2 {
		t.Errorf("expected 2 commits in db (no duplicates), got %d", len(commits))
	}
}
