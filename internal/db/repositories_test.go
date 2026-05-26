package db

import (
	"testing"
	"time"

	"go-github-tracker/internal/models"
)

func TestCreateRepository(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "golang",
		RepoName:  "go",
		Provider:  "github",
	}

	err = db.CreateRepository(repo)
	if err != nil {
		t.Fatalf("CreateRepository failed: %v", err)
	}

	if repo.ID == 0 {
		t.Error("expected repo.ID to be set after creation")
	}
}

func TestCreateRepositoryWithGitLab(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "gitlab-org",
		RepoName:  "gitlab",
		Provider:  "gitlab",
	}

	err = db.CreateRepository(repo)
	if err != nil {
		t.Fatalf("CreateRepository failed: %v", err)
	}

	if repo.ID == 0 {
		t.Error("expected repo.ID to be set after creation")
	}

	// Verify provider was stored correctly
	fetched, err := db.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("GetRepository failed: %v", err)
	}

	if fetched.Provider != "gitlab" {
		t.Errorf("expected Provider 'gitlab', got '%s'", fetched.Provider)
	}
}

func TestGetRepository(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{
		RepoOwner: "golang",
		RepoName:  "go",
		Provider:  "github",
	}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("CreateRepository failed: %v", err)
	}

	// Fetch it back
	fetched, err := db.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("GetRepository failed: %v", err)
	}

	if fetched.RepoOwner != "golang" {
		t.Errorf("expected RepoOwner 'golang', got '%s'", fetched.RepoOwner)
	}
	if fetched.RepoName != "go" {
		t.Errorf("expected RepoName 'go', got '%s'", fetched.RepoName)
	}
	if fetched.Provider != "github" {
		t.Errorf("expected Provider 'github', got '%s'", fetched.Provider)
	}
}

func TestListRepositories(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create two repositories
	db.CreateRepository(&models.Repository{RepoOwner: "golang", RepoName: "go", Provider: "github"})
	db.CreateRepository(&models.Repository{RepoOwner: "docker", RepoName: "cli", Provider: "github"})

	repos, err := db.ListRepositories()
	if err != nil {
		t.Fatalf("ListRepositories failed: %v", err)
	}

	if len(repos) != 2 {
		t.Errorf("expected 2 repositories, got %d", len(repos))
	}
}

func TestDeleteRepository(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{RepoOwner: "golang", RepoName: "go", Provider: "github"}
	db.CreateRepository(repo)

	err = db.DeleteRepository(repo.ID)
	if err != nil {
		t.Fatalf("DeleteRepository failed: %v", err)
	}

	repos, _ := db.ListRepositories()
	if len(repos) != 0 {
		t.Errorf("expected 0 repositories after delete, got %d", len(repos))
	}
}

func TestUpdateRepositoryLastFetched(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{
		RepoOwner: "golang",
		RepoName:  "go",
		Provider:  "github",
	}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("CreateRepository failed: %v", err)
	}

	// Update last fetched time
	fetchTime := time.Now().UTC()
	if err := db.UpdateRepositoryLastFetched(repo.ID, fetchTime); err != nil {
		t.Fatalf("UpdateRepositoryLastFetched failed: %v", err)
	}

	// Verify the update
	fetched, err := db.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("GetRepository failed: %v", err)
	}

	if fetched.LastFetchedAt == nil {
		t.Error("expected LastFetchedAt to be set")
	} else {
		// Compare timestamps (truncate to second for SQLite compatibility)
		if fetched.LastFetchedAt.Truncate(time.Second) != fetchTime.Truncate(time.Second) {
			t.Errorf("expected LastFetchedAt %v, got %v", fetchTime, *fetched.LastFetchedAt)
		}
	}
}
