package issues

import (
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func TestMatchText(t *testing.T) {
	tests := []struct {
		name     string
		pattern  string
		text     string
		expected []string
	}{
		{
			name:     "JIRA pattern - single match",
			pattern:  `([A-Z]+-\d+)`,
			text:     "Fix bug in PROJ-123 for authentication",
			expected: []string{"PROJ-123"},
		},
		{
			name:     "JIRA pattern - multiple matches",
			pattern:  `([A-Z]+-\d+)`,
			text:     "Implement PROJ-456 and resolve PROJ-789",
			expected: []string{"PROJ-456", "PROJ-789"},
		},
		{
			name:     "GitHub issue pattern - single match",
			pattern:  `#(\d+)`,
			text:     "Close #42 with this fix",
			expected: []string{"42"},
		},
		{
			name:     "GitHub issue pattern - multiple matches",
			pattern:  `#(\d+)`,
			text:     "Fixes #10 and addresses #20 and #30",
			expected: []string{"10", "20", "30"},
		},
		{
			name:     "No matches",
			pattern:  `([A-Z]+-\d+)`,
			text:     "No issue references here",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := MatchText(tt.pattern, tt.text)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != len(tt.expected) {
				t.Fatalf("expected %d matches, got %d", len(tt.expected), len(results))
			}

			for i, exp := range tt.expected {
				if results[i] != exp {
					t.Errorf("match[%d]: expected %q, got %q", i, exp, results[i])
				}
			}
		})
	}
}

func TestMatchText_InvalidPattern(t *testing.T) {
	_, err := MatchText(`[invalid(`, "some text")
	if err == nil {
		t.Error("expected error for invalid pattern, got nil")
	}
}

func TestMatcherMatch(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a test repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create issue patterns
	jiraPattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://company.atlassian.net/browse/",
	}
	if err := database.CreateIssuePattern(jiraPattern); err != nil {
		t.Fatalf("failed to create JIRA pattern: %v", err)
	}

	ghPattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "GitHub Issues",
		RegexPattern: `#(\d+)`,
		BaseURL:      "https://github.com/testowner/testrepo/issues/",
	}
	if err := database.CreateIssuePattern(ghPattern); err != nil {
		t.Fatalf("failed to create GitHub pattern: %v", err)
	}

	// Test matcher
	matcher := NewMatcher(database)

	tests := []struct {
		name     string
		message  string
		expected []MatchResult
	}{
		{
			name:    "JIRA match",
			message: "Fix bug in PROJ-123",
			expected: []MatchResult{
				{
					PatternID:   jiraPattern.ID,
					PatternName: "JIRA",
					IssueKey:    "PROJ-123",
					IssueURL:    "https://company.atlassian.net/browse/PROJ-123",
				},
			},
		},
		{
			name:    "GitHub match",
			message: "Close #42",
			expected: []MatchResult{
				{
					PatternID:   ghPattern.ID,
					PatternName: "GitHub Issues",
					IssueKey:    "42",
					IssueURL:    "https://github.com/testowner/testrepo/issues/42",
				},
			},
		},
		{
			name:    "Multiple patterns",
			message: "Fix PROJ-456 and close #78",
			expected: []MatchResult{
				{
					PatternID:   jiraPattern.ID,
					PatternName: "JIRA",
					IssueKey:    "PROJ-456",
					IssueURL:    "https://company.atlassian.net/browse/PROJ-456",
				},
				{
					PatternID:   ghPattern.ID,
					PatternName: "GitHub Issues",
					IssueKey:    "78",
					IssueURL:    "https://github.com/testowner/testrepo/issues/78",
				},
			},
		},
		{
			name:     "No matches",
			message:  "Regular commit message",
			expected: []MatchResult{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			results, err := matcher.Match(repo.ID, tt.message)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(results) != len(tt.expected) {
				t.Fatalf("expected %d results, got %d", len(tt.expected), len(results))
			}

			for i, exp := range tt.expected {
				if results[i].PatternID != exp.PatternID {
					t.Errorf("result[%d].PatternID: expected %d, got %d", i, exp.PatternID, results[i].PatternID)
				}
				if results[i].PatternName != exp.PatternName {
					t.Errorf("result[%d].PatternName: expected %q, got %q", i, exp.PatternName, results[i].PatternName)
				}
				if results[i].IssueKey != exp.IssueKey {
					t.Errorf("result[%d].IssueKey: expected %q, got %q", i, exp.IssueKey, results[i].IssueKey)
				}
				if results[i].IssueURL != exp.IssueURL {
					t.Errorf("result[%d].IssueURL: expected %q, got %q", i, exp.IssueURL, results[i].IssueURL)
				}
			}
		})
	}
}

func TestMatcherProcessCommit(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create test repository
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
		t.Fatalf("failed to create pattern: %v", err)
	}

	// Create commit
	commit := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123",
		Message:    "Fix PROJ-123 and PROJ-456",
		AuthorName: "Test Author",
		AuthorDate: time.Now(),
	}
	if err := database.CreateCommit(commit); err != nil {
		t.Fatalf("failed to create commit: %v", err)
	}

	// Process commit
	matcher := NewMatcher(database)
	if err := matcher.ProcessCommit(commit); err != nil {
		t.Fatalf("failed to process commit: %v", err)
	}

	// Verify commit issues were created
	issues, err := database.ListCommitIssues(commit.ID)
	if err != nil {
		t.Fatalf("failed to list commit issues: %v", err)
	}

	if len(issues) != 2 {
		t.Fatalf("expected 2 issues, got %d", len(issues))
	}

	expectedKeys := []string{"PROJ-123", "PROJ-456"}
	expectedURLs := []string{
		"https://company.atlassian.net/browse/PROJ-123",
		"https://company.atlassian.net/browse/PROJ-456",
	}

	for i, issue := range issues {
		if issue.CommitID != commit.ID {
			t.Errorf("issue[%d].CommitID: expected %d, got %d", i, commit.ID, issue.CommitID)
		}
		if issue.IssueKey != expectedKeys[i] {
			t.Errorf("issue[%d].IssueKey: expected %q, got %q", i, expectedKeys[i], issue.IssueKey)
		}
		if issue.IssueURL != expectedURLs[i] {
			t.Errorf("issue[%d].IssueURL: expected %q, got %q", i, expectedURLs[i], issue.IssueURL)
		}
	}
}

func TestMatcherInvalidPattern(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create test db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create test repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create invalid pattern
	invalidPattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "Invalid",
		RegexPattern: `[invalid(`,
		BaseURL:      "https://example.com/",
	}
	if err := database.CreateIssuePattern(invalidPattern); err != nil {
		t.Fatalf("failed to create invalid pattern: %v", err)
	}

	// Create valid pattern
	validPattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://company.atlassian.net/browse/",
	}
	if err := database.CreateIssuePattern(validPattern); err != nil {
		t.Fatalf("failed to create valid pattern: %v", err)
	}

	// Test matcher - should skip invalid pattern and use valid one
	matcher := NewMatcher(database)
	results, err := matcher.Match(repo.ID, "Fix PROJ-123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have 1 result from the valid pattern
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].PatternID != validPattern.ID {
		t.Errorf("expected PatternID %d, got %d", validPattern.ID, results[0].PatternID)
	}
	if results[0].IssueKey != "PROJ-123" {
		t.Errorf("expected IssueKey %q, got %q", "PROJ-123", results[0].IssueKey)
	}
}
