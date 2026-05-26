package db

import (
	"testing"

	"go-github-tracker/internal/models"
)

func TestCreateIssuePattern(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository first
	repo := &models.Repository{RepoOwner: "acme", RepoName: "project"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create an issue pattern
	pattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://company.atlassian.net/browse/",
	}

	err = db.CreateIssuePattern(pattern)
	if err != nil {
		t.Fatalf("CreateIssuePattern failed: %v", err)
	}

	if pattern.ID == 0 {
		t.Error("expected pattern.ID to be set after creation")
	}

	if pattern.CreatedAt == nil {
		t.Error("expected pattern.CreatedAt to be set after creation")
	}
}

func TestGetIssuePattern(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "acme", RepoName: "project"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create an issue pattern
	pattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://company.atlassian.net/browse/",
	}
	if err := db.CreateIssuePattern(pattern); err != nil {
		t.Fatalf("failed to create issue pattern: %v", err)
	}

	// Get the pattern
	fetched, err := db.GetIssuePattern(pattern.ID)
	if err != nil {
		t.Fatalf("GetIssuePattern failed: %v", err)
	}

	if fetched == nil {
		t.Fatal("expected pattern to be found, got nil")
	}

	if fetched.Name != "JIRA" {
		t.Errorf("expected Name 'JIRA', got '%s'", fetched.Name)
	}
	if fetched.RegexPattern != `([A-Z]+-\d+)` {
		t.Errorf("expected RegexPattern '([A-Z]+-\\d+)', got '%s'", fetched.RegexPattern)
	}
	if fetched.BaseURL != "https://company.atlassian.net/browse/" {
		t.Errorf("expected BaseURL 'https://company.atlassian.net/browse/', got '%s'", fetched.BaseURL)
	}
	if fetched.RepoID != repo.ID {
		t.Errorf("expected RepoID %d, got %d", repo.ID, fetched.RepoID)
	}

	// Try to get non-existent pattern
	notFound, err := db.GetIssuePattern(9999)
	if err != nil {
		t.Fatalf("GetIssuePattern failed for non-existent pattern: %v", err)
	}
	if notFound != nil {
		t.Error("expected nil for non-existent pattern, got a pattern")
	}
}

func TestListIssuePatterns(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create two repositories
	repo1 := &models.Repository{RepoOwner: "acme", RepoName: "project1"}
	if err := db.CreateRepository(repo1); err != nil {
		t.Fatalf("failed to create repository 1: %v", err)
	}

	repo2 := &models.Repository{RepoOwner: "acme", RepoName: "project2"}
	if err := db.CreateRepository(repo2); err != nil {
		t.Fatalf("failed to create repository 2: %v", err)
	}

	// Create patterns for repo1
	patterns := []*models.IssuePattern{
		{
			RepoID:       repo1.ID,
			Name:         "JIRA",
			RegexPattern: `([A-Z]+-\d+)`,
			BaseURL:      "https://company.atlassian.net/browse/",
		},
		{
			RepoID:       repo1.ID,
			Name:         "GitHub Issues",
			RegexPattern: `#(\d+)`,
			BaseURL:      "https://github.com/acme/project1/issues/",
		},
	}

	for _, p := range patterns {
		if err := db.CreateIssuePattern(p); err != nil {
			t.Fatalf("failed to create pattern: %v", err)
		}
	}

	// Create a pattern for repo2
	pattern2 := &models.IssuePattern{
		RepoID:       repo2.ID,
		Name:         "Linear",
		RegexPattern: `LIN-(\d+)`,
		BaseURL:      "https://linear.app/issue/",
	}
	if err := db.CreateIssuePattern(pattern2); err != nil {
		t.Fatalf("failed to create pattern for repo2: %v", err)
	}

	// List patterns for repo1
	list, err := db.ListIssuePatterns(repo1.ID)
	if err != nil {
		t.Fatalf("ListIssuePatterns failed: %v", err)
	}

	if len(list) != 2 {
		t.Errorf("expected 2 patterns for repo1, got %d", len(list))
	}

	// Verify they belong to repo1
	for _, p := range list {
		if p.RepoID != repo1.ID {
			t.Errorf("expected RepoID %d, got %d", repo1.ID, p.RepoID)
		}
	}

	// List patterns for repo2
	list2, err := db.ListIssuePatterns(repo2.ID)
	if err != nil {
		t.Fatalf("ListIssuePatterns failed for repo2: %v", err)
	}

	if len(list2) != 1 {
		t.Errorf("expected 1 pattern for repo2, got %d", len(list2))
	}

	// List patterns for non-existent repo
	list3, err := db.ListIssuePatterns(9999)
	if err != nil {
		t.Fatalf("ListIssuePatterns failed for non-existent repo: %v", err)
	}

	if len(list3) != 0 {
		t.Errorf("expected 0 patterns for non-existent repo, got %d", len(list3))
	}
}

func TestDeleteIssuePattern(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "acme", RepoName: "project"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create an issue pattern
	pattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://company.atlassian.net/browse/",
	}
	if err := db.CreateIssuePattern(pattern); err != nil {
		t.Fatalf("failed to create issue pattern: %v", err)
	}

	// Delete the pattern
	err = db.DeleteIssuePattern(pattern.ID)
	if err != nil {
		t.Fatalf("DeleteIssuePattern failed: %v", err)
	}

	// Verify it's gone
	fetched, err := db.GetIssuePattern(pattern.ID)
	if err != nil {
		t.Fatalf("GetIssuePattern failed: %v", err)
	}
	if fetched != nil {
		t.Error("expected pattern to be deleted, but it still exists")
	}

	// Try to delete non-existent pattern (should not error)
	err = db.DeleteIssuePattern(9999)
	if err != nil {
		t.Errorf("DeleteIssuePattern failed for non-existent pattern: %v", err)
	}
}

func TestCreateCommitIssue(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository and commit
	repo := &models.Repository{RepoOwner: "acme", RepoName: "project"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	commit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123",
		Message:    "Fix PROJ-123: Update feature",
		AuthorName: "John Doe",
	}
	if err := db.CreateCommit(commit); err != nil {
		t.Fatalf("failed to create commit: %v", err)
	}

	// Create a commit issue
	issue := &models.CommitIssue{
		CommitID: commit.ID,
		IssueKey: "PROJ-123",
		IssueURL: "https://company.atlassian.net/browse/PROJ-123",
	}

	err = db.CreateCommitIssue(issue)
	if err != nil {
		t.Fatalf("CreateCommitIssue failed: %v", err)
	}

	if issue.ID == 0 {
		t.Error("expected issue.ID to be set after creation")
	}
}

func TestListCommitIssues(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository and commits
	repo := &models.Repository{RepoOwner: "acme", RepoName: "project"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	commit1 := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123",
		Message:    "Fix PROJ-123 and PROJ-456",
		AuthorName: "John Doe",
	}
	if err := db.CreateCommit(commit1); err != nil {
		t.Fatalf("failed to create commit1: %v", err)
	}

	commit2 := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "def456",
		Message:    "Update PROJ-789",
		AuthorName: "Jane Doe",
	}
	if err := db.CreateCommit(commit2); err != nil {
		t.Fatalf("failed to create commit2: %v", err)
	}

	// Create issues for commit1
	issues1 := []*models.CommitIssue{
		{
			CommitID: commit1.ID,
			IssueKey: "PROJ-123",
			IssueURL: "https://company.atlassian.net/browse/PROJ-123",
		},
		{
			CommitID: commit1.ID,
			IssueKey: "PROJ-456",
			IssueURL: "https://company.atlassian.net/browse/PROJ-456",
		},
	}

	for _, issue := range issues1 {
		if err := db.CreateCommitIssue(issue); err != nil {
			t.Fatalf("failed to create issue: %v", err)
		}
	}

	// Create issue for commit2
	issue2 := &models.CommitIssue{
		CommitID: commit2.ID,
		IssueKey: "PROJ-789",
		IssueURL: "https://company.atlassian.net/browse/PROJ-789",
	}
	if err := db.CreateCommitIssue(issue2); err != nil {
		t.Fatalf("failed to create issue for commit2: %v", err)
	}

	// List issues for commit1
	list, err := db.ListCommitIssues(commit1.ID)
	if err != nil {
		t.Fatalf("ListCommitIssues failed: %v", err)
	}

	if len(list) != 2 {
		t.Errorf("expected 2 issues for commit1, got %d", len(list))
	}

	// Verify they belong to commit1
	for _, issue := range list {
		if issue.CommitID != commit1.ID {
			t.Errorf("expected CommitID %d, got %d", commit1.ID, issue.CommitID)
		}
	}

	// List issues for commit2
	list2, err := db.ListCommitIssues(commit2.ID)
	if err != nil {
		t.Fatalf("ListCommitIssues failed for commit2: %v", err)
	}

	if len(list2) != 1 {
		t.Errorf("expected 1 issue for commit2, got %d", len(list2))
	}

	// List issues for non-existent commit
	list3, err := db.ListCommitIssues(9999)
	if err != nil {
		t.Fatalf("ListCommitIssues failed for non-existent commit: %v", err)
	}

	if len(list3) != 0 {
		t.Errorf("expected 0 issues for non-existent commit, got %d", len(list3))
	}
}

func TestCascadeDeleteCommitIssues(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create repository and commit
	repo := &models.Repository{RepoOwner: "acme", RepoName: "project"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	commit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123",
		Message:    "Fix PROJ-123",
		AuthorName: "John Doe",
	}
	if err := db.CreateCommit(commit); err != nil {
		t.Fatalf("failed to create commit: %v", err)
	}

	// Create a commit issue
	issue := &models.CommitIssue{
		CommitID: commit.ID,
		IssueKey: "PROJ-123",
		IssueURL: "https://company.atlassian.net/browse/PROJ-123",
	}
	if err := db.CreateCommitIssue(issue); err != nil {
		t.Fatalf("failed to create issue: %v", err)
	}

	// Delete the commit - issues should cascade delete
	_, err = db.Exec("DELETE FROM commits WHERE id = ?", commit.ID)
	if err != nil {
		t.Fatalf("failed to delete commit: %v", err)
	}

	// Verify the issue is gone
	issues, err := db.ListCommitIssues(commit.ID)
	if err != nil {
		t.Fatalf("ListCommitIssues failed: %v", err)
	}

	if len(issues) != 0 {
		t.Errorf("expected 0 issues after commit deletion, got %d", len(issues))
	}
}
