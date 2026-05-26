package services

import (
	"fmt"
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/issues"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/providers"
)

// mockProvider is a mock implementation of Provider for testing
type mockProvider struct {
	name           string
	commits        []*models.Commit
	fetchCommitsErr error
}

func newMockProvider(name string) *mockProvider {
	return &mockProvider{
		name:    name,
		commits: make([]*models.Commit, 0),
	}
}

func (m *mockProvider) GetName() string {
	return m.name
}

func (m *mockProvider) GetDisplayName() string {
	return m.name
}

func (m *mockProvider) FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error) {
	if m.fetchCommitsErr != nil {
		return nil, m.fetchCommitsErr
	}
	return m.commits, nil
}

func (m *mockProvider) FetchTags(owner, repo string) ([]*models.Tag, error) {
	return nil, nil
}

func (m *mockProvider) GetCommitURL(owner, repo, sha string) string {
	return fmt.Sprintf("https://%s.com/%s/%s/commit/%s", m.name, owner, repo, sha)
}

func (m *mockProvider) GetTagURL(owner, repo, tag string) string {
	return ""
}

func TestNewCommitFetcher(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	pm := providers.NewProviderManager()
	matcher := issues.NewMatcher(database)

	fetcher := NewCommitFetcher(database, pm, matcher)
	if fetcher == nil {
		t.Error("expected non-nil CommitFetcher")
	}
	if fetcher.db != database {
		t.Error("db not set correctly")
	}
	if fetcher.pm != pm {
		t.Error("provider manager not set correctly")
	}
	if fetcher.matcher != matcher {
		t.Error("matcher not set correctly")
	}
}

func TestFetchCommits_Success(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Set up mock provider with commits
	mock := newMockProvider("github")
	now := time.Now()
	mock.commits = []*models.Commit{
		{
			SHA:        "sha1",
			Message:    "First commit",
			AuthorName: "Alice",
			AuthorDate: now.Add(-2 * time.Hour),
			HTMLURL:    "https://github.com/testowner/testrepo/commit/sha1",
		},
		{
			SHA:        "sha2",
			Message:    "Second commit",
			AuthorName: "Bob",
			AuthorDate: now.Add(-1 * time.Hour),
			HTMLURL:    "https://github.com/testowner/testrepo/commit/sha2",
		},
	}

	pm := providers.NewProviderManager()
	pm.Register(mock)

	matcher := issues.NewMatcher(database)
	fetcher := NewCommitFetcher(database, pm, matcher)

	// Fetch commits
	err = fetcher.FetchCommits(repo)
	if err != nil {
		t.Fatalf("FetchCommits failed: %v", err)
	}

	// Verify commits were stored
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}

	if len(commits) != 2 {
		t.Fatalf("expected 2 commits, got %d", len(commits))
	}

	// Verify commit details
	if commits[0].SHA != "sha2" && commits[1].SHA != "sha2" {
		t.Error("expected sha2 to be stored")
	}
	if commits[0].SHA != "sha1" && commits[1].SHA != "sha1" {
		t.Error("expected sha1 to be stored")
	}

	// Verify last_fetched_at was updated
	updatedRepo, err := database.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("failed to get updated repository: %v", err)
	}
	if updatedRepo.LastFetchedAt == nil {
		t.Error("expected last_fetched_at to be set")
	}
}

func TestFetchCommits_WithIssueMatching(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create issue pattern
	pattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://company.atlassian.net/browse/",
	}
	if err := database.CreateIssuePattern(pattern); err != nil {
		t.Fatalf("failed to create issue pattern: %v", err)
	}

	// Set up mock provider with commits containing issue references
	mock := newMockProvider("github")
	now := time.Now()
	mock.commits = []*models.Commit{
		{
			SHA:        "sha1",
			Message:    "Fix bug in PROJ-123",
			AuthorName: "Alice",
			AuthorDate: now,
			HTMLURL:    "https://github.com/testowner/testrepo/commit/sha1",
		},
	}

	pm := providers.NewProviderManager()
	pm.Register(mock)

	matcher := issues.NewMatcher(database)
	fetcher := NewCommitFetcher(database, pm, matcher)

	// Fetch commits
	err = fetcher.FetchCommits(repo)
	if err != nil {
		t.Fatalf("FetchCommits failed: %v", err)
	}

	// Verify commit was stored
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}

	if len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(commits))
	}

	// Verify issue was extracted
	commitIssues, err := database.ListCommitIssues(commits[0].ID)
	if err != nil {
		t.Fatalf("failed to list commit issues: %v", err)
	}

	if len(commitIssues) != 1 {
		t.Fatalf("expected 1 commit issue, got %d", len(commitIssues))
	}

	if commitIssues[0].IssueKey != "PROJ-123" {
		t.Errorf("expected issue key PROJ-123, got %s", commitIssues[0].IssueKey)
	}
	if commitIssues[0].IssueURL != "https://company.atlassian.net/browse/PROJ-123" {
		t.Errorf("unexpected issue URL: %s", commitIssues[0].IssueURL)
	}
}

func TestFetchCommits_NoProvider(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository with non-existent provider
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "nonexistent",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	pm := providers.NewProviderManager()
	matcher := issues.NewMatcher(database)
	fetcher := NewCommitFetcher(database, pm, matcher)

	// Should not error, just log and return
	err = fetcher.FetchCommits(repo)
	if err != nil {
		t.Errorf("expected no error when provider not found, got: %v", err)
	}
}

func TestFetchCommits_ProviderError(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Set up mock provider to return error
	mock := newMockProvider("github")
	mock.fetchCommitsErr = fmt.Errorf("API rate limit exceeded")

	pm := providers.NewProviderManager()
	pm.Register(mock)

	matcher := issues.NewMatcher(database)
	fetcher := NewCommitFetcher(database, pm, matcher)

	// Should propagate the error
	err = fetcher.FetchCommits(repo)
	if err == nil {
		t.Error("expected error from provider, got nil")
	}
	if err.Error() != "API rate limit exceeded" {
		t.Errorf("expected 'API rate limit exceeded', got: %v", err)
	}
}

func TestFetchCommits_WithSince(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository with last_fetched_at
	lastFetch := time.Now().Add(-24 * time.Hour)
	repo := &models.Repository{
		RepoOwner:     "testowner",
		RepoName:      "testrepo",
		Provider:      "github",
		LastFetchedAt: &lastFetch,
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Update last_fetched_at manually since CreateRepository doesn't set it
	if err := database.UpdateRepositoryLastFetched(repo.ID, lastFetch); err != nil {
		t.Fatalf("failed to update last_fetched_at: %v", err)
	}

	// Reload repository to get the updated timestamp
	repo, err = database.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("failed to get repository: %v", err)
	}

	// Set up mock provider
	mock := newMockProvider("github")
	mock.commits = []*models.Commit{
		{
			SHA:        "sha1",
			Message:    "New commit",
			AuthorName: "Alice",
			AuthorDate: time.Now(),
			HTMLURL:    "https://github.com/testowner/testrepo/commit/sha1",
		},
	}

	pm := providers.NewProviderManager()
	pm.Register(mock)

	matcher := issues.NewMatcher(database)
	fetcher := NewCommitFetcher(database, pm, matcher)

	// Fetch commits
	err = fetcher.FetchCommits(repo)
	if err != nil {
		t.Fatalf("FetchCommits failed: %v", err)
	}

	// Verify commits were fetched
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}

	if len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(commits))
	}
}

func TestFetchCommits_UpsertExisting(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Pre-insert a commit
	existingCommit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "sha1",
		Message:    "Old message",
		AuthorName: "Alice",
		AuthorDate: time.Now().Add(-1 * time.Hour),
		HTMLURL:    "https://github.com/testowner/testrepo/commit/sha1",
	}
	if err := database.UpsertCommit(existingCommit); err != nil {
		t.Fatalf("failed to insert existing commit: %v", err)
	}

	// Set up mock provider with updated commit
	mock := newMockProvider("github")
	mock.commits = []*models.Commit{
		{
			SHA:        "sha1",
			Message:    "Updated message",
			AuthorName: "Alice Updated",
			AuthorDate: time.Now(),
			HTMLURL:    "https://github.com/testowner/testrepo/commit/sha1",
		},
	}

	pm := providers.NewProviderManager()
	pm.Register(mock)

	matcher := issues.NewMatcher(database)
	fetcher := NewCommitFetcher(database, pm, matcher)

	// Fetch commits
	err = fetcher.FetchCommits(repo)
	if err != nil {
		t.Fatalf("FetchCommits failed: %v", err)
	}

	// Verify commit was updated, not duplicated
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}

	if len(commits) != 1 {
		t.Fatalf("expected 1 commit (upserted), got %d", len(commits))
	}

	if commits[0].Message != "Updated message" {
		t.Errorf("expected message to be updated to 'Updated message', got: %s", commits[0].Message)
	}
}

func TestFetchCommits_NilMatcher(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Set up mock provider
	mock := newMockProvider("github")
	mock.commits = []*models.Commit{
		{
			SHA:        "sha1",
			Message:    "Fix PROJ-123",
			AuthorName: "Alice",
			AuthorDate: time.Now(),
			HTMLURL:    "https://github.com/testowner/testrepo/commit/sha1",
		},
	}

	pm := providers.NewProviderManager()
	pm.Register(mock)

	// Create fetcher with nil matcher
	fetcher := NewCommitFetcher(database, pm, nil)

	// Should not panic or error
	err = fetcher.FetchCommits(repo)
	if err != nil {
		t.Fatalf("FetchCommits failed: %v", err)
	}

	// Verify commit was stored
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}

	if len(commits) != 1 {
		t.Fatalf("expected 1 commit, got %d", len(commits))
	}
}
