package issues

import (
	"regexp"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

type Matcher struct {
	db *db.DB
}

func NewMatcher(database *db.DB) *Matcher {
	return &Matcher{db: database}
}

// Match extracts issue keys from commit message using repo patterns
func (m *Matcher) Match(repoID int64, message string) ([]MatchResult, error) {
	patterns, err := m.db.ListIssuePatterns(repoID)
	if err != nil {
		return nil, err
	}

	var results []MatchResult
	for _, p := range patterns {
		re, err := regexp.Compile(p.RegexPattern)
		if err != nil {
			continue // skip invalid patterns
		}

		matches := re.FindAllStringSubmatch(message, -1)
		for _, match := range matches {
			if len(match) > 1 {
				key := match[1] // first capture group
				results = append(results, MatchResult{
					PatternID:   p.ID,
					PatternName: p.Name,
					IssueKey:    key,
					IssueURL:    p.BaseURL + key,
				})
			}
		}
	}
	return results, nil
}

// MatchResult represents an extracted issue reference
type MatchResult struct {
	PatternID   int64
	PatternName string
	IssueKey    string
	IssueURL    string
}

// ProcessCommit extracts issues from commit and saves to DB
func (m *Matcher) ProcessCommit(commit *models.Commit) error {
	results, err := m.Match(commit.RepoID, commit.Message)
	if err != nil {
		return err
	}

	for _, r := range results {
		ci := &models.CommitIssue{
			CommitID: commit.ID,
			IssueKey: r.IssueKey,
			IssueURL: r.IssueURL,
		}
		if err := m.db.CreateCommitIssue(ci); err != nil {
			return err
		}
	}
	return nil
}

// MatchText extracts issues from text without DB lookup (for testing patterns)
func MatchText(pattern, text string) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}

	var results []string
	matches := re.FindAllStringSubmatch(text, -1)
	for _, match := range matches {
		if len(match) > 1 {
			results = append(results, match[1])
		}
	}
	return results, nil
}

// ReprocessRepository re-extracts issues from all commits in a repository
// This is useful when issue patterns are added/modified after commits were fetched
func (m *Matcher) ReprocessRepository(repoID int64) error {
	// Delete existing commit_issues for this repo
	if err := m.db.DeleteCommitIssuesByRepository(repoID); err != nil {
		return err
	}

	// Get all commits for the repo
	commits, err := m.db.ListCommits(repoID, 10000, 0) // Get up to 10k commits
	if err != nil {
		return err
	}

	// Re-process each commit
	for _, commit := range commits {
		if err := m.ProcessCommit(commit); err != nil {
			// Log but continue - don't fail the whole operation for one commit
			continue
		}
	}
	return nil
}
