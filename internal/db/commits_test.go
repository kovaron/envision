package db

import (
	"testing"
	"time"

	"go-github-tracker/internal/models"
)

func TestCreateCommit(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository first
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create a commit
	now := time.Now()
	commit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123def456",
		Message:    "Initial commit",
		AuthorName: "John Doe",
		AuthorDate: now,
		HTMLURL:    "https://github.com/golang/go/commit/abc123def456",
	}

	err = db.CreateCommit(commit)
	if err != nil {
		t.Fatalf("CreateCommit failed: %v", err)
	}

	if commit.ID == 0 {
		t.Error("expected commit.ID to be set after creation")
	}

	// Try to create duplicate - should fail
	duplicate := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123def456",
		Message:    "Different message",
		AuthorName: "Jane Doe",
		AuthorDate: now,
	}
	err = db.CreateCommit(duplicate)
	if err == nil {
		t.Error("expected error when creating duplicate commit, got nil")
	}
}

func TestGetCommit(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create a commit
	now := time.Now().Truncate(time.Second)
	commit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123def456",
		Message:    "Initial commit",
		AuthorName: "John Doe",
		AuthorDate: now,
		HTMLURL:    "https://github.com/golang/go/commit/abc123def456",
	}
	if err := db.CreateCommit(commit); err != nil {
		t.Fatalf("failed to create commit: %v", err)
	}

	// Get the commit
	fetched, err := db.GetCommit(repo.ID, "abc123def456")
	if err != nil {
		t.Fatalf("GetCommit failed: %v", err)
	}

	if fetched == nil {
		t.Fatal("expected commit to be found, got nil")
	}

	if fetched.SHA != "abc123def456" {
		t.Errorf("expected SHA 'abc123def456', got '%s'", fetched.SHA)
	}
	if fetched.AuthorName != "John Doe" {
		t.Errorf("expected AuthorName 'John Doe', got '%s'", fetched.AuthorName)
	}
	if fetched.Message != "Initial commit" {
		t.Errorf("expected Message 'Initial commit', got '%s'", fetched.Message)
	}
	if fetched.HTMLURL != "https://github.com/golang/go/commit/abc123def456" {
		t.Errorf("expected HTMLURL 'https://github.com/golang/go/commit/abc123def456', got '%s'", fetched.HTMLURL)
	}
	if !fetched.AuthorDate.Equal(now) {
		t.Errorf("expected AuthorDate %v, got %v", now, fetched.AuthorDate)
	}
	if fetched.FetchedAt == nil {
		t.Error("expected FetchedAt to be set, got nil")
	}

	// Try to get non-existent commit
	notFound, err := db.GetCommit(repo.ID, "nonexistent")
	if err != nil {
		t.Fatalf("GetCommit failed for non-existent commit: %v", err)
	}
	if notFound != nil {
		t.Error("expected nil for non-existent commit, got a commit")
	}
}

func TestListCommits(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create 10 commits with different dates
	baseTime := time.Now().Add(-10 * time.Hour).Truncate(time.Second)
	for i := 0; i < 10; i++ {
		commit := &models.Commit{
			RepoID:     repo.ID,
			SHA:        string(rune('a'+i)) + "bc123",
			Message:    "Commit " + string(rune('0'+i)),
			AuthorName: "Author",
			AuthorDate: baseTime.Add(time.Duration(i) * time.Hour),
		}
		if err := db.CreateCommit(commit); err != nil {
			t.Fatalf("failed to create commit %d: %v", i, err)
		}
	}

	// Test listing with limit
	commits, err := db.ListCommits(repo.ID, 5, 0)
	if err != nil {
		t.Fatalf("ListCommits failed: %v", err)
	}

	if len(commits) != 5 {
		t.Errorf("expected 5 commits, got %d", len(commits))
	}

	// Verify ordering (most recent first by author_date)
	for i := 0; i < len(commits)-1; i++ {
		if commits[i].AuthorDate.Before(commits[i+1].AuthorDate) {
			t.Error("commits are not ordered by author_date DESC")
		}
	}

	// Test pagination with offset
	commits2, err := db.ListCommits(repo.ID, 5, 5)
	if err != nil {
		t.Fatalf("ListCommits with offset failed: %v", err)
	}

	if len(commits2) != 5 {
		t.Errorf("expected 5 commits with offset, got %d", len(commits2))
	}

	// Verify no overlap
	for _, c1 := range commits {
		for _, c2 := range commits2 {
			if c1.SHA == c2.SHA {
				t.Error("found overlapping commits between pages")
			}
		}
	}

	// Test with limit larger than available
	allCommits, err := db.ListCommits(repo.ID, 100, 0)
	if err != nil {
		t.Fatalf("ListCommits with large limit failed: %v", err)
	}

	if len(allCommits) != 10 {
		t.Errorf("expected 10 commits, got %d", len(allCommits))
	}
}

func TestUpsertCommit(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Upsert a new commit
	now := time.Now().Truncate(time.Second)
	commit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123def456",
		Message:    "Initial commit",
		AuthorName: "John Doe",
		AuthorDate: now,
		HTMLURL:    "https://github.com/golang/go/commit/abc123def456",
	}

	err = db.UpsertCommit(commit)
	if err != nil {
		t.Fatalf("UpsertCommit failed: %v", err)
	}

	// Verify it was inserted
	fetched, err := db.GetCommit(repo.ID, "abc123def456")
	if err != nil {
		t.Fatalf("GetCommit failed: %v", err)
	}
	if fetched.Message != "Initial commit" {
		t.Errorf("expected message 'Initial commit', got '%s'", fetched.Message)
	}

	// Upsert the same SHA with different data (should replace)
	commit.Message = "Updated message"
	commit.AuthorName = "Jane Doe"
	err = db.UpsertCommit(commit)
	if err != nil {
		t.Fatalf("UpsertCommit (update) failed: %v", err)
	}

	// Verify it was updated
	fetched2, err := db.GetCommit(repo.ID, "abc123def456")
	if err != nil {
		t.Fatalf("GetCommit after update failed: %v", err)
	}
	if fetched2.Message != "Updated message" {
		t.Errorf("expected message 'Updated message', got '%s'", fetched2.Message)
	}
	if fetched2.AuthorName != "Jane Doe" {
		t.Errorf("expected author 'Jane Doe', got '%s'", fetched2.AuthorName)
	}

	// Verify there's still only one commit
	commits, err := db.ListCommits(repo.ID, 100, 0)
	if err != nil {
		t.Fatalf("ListCommits failed: %v", err)
	}
	if len(commits) != 1 {
		t.Errorf("expected 1 commit after upsert, got %d", len(commits))
	}
}
