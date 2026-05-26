package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateIssuePattern creates a new issue pattern in the database
func (d *DB) CreateIssuePattern(pattern *models.IssuePattern) error {
	result, err := d.Exec(
		`INSERT INTO issue_patterns (repo_id, name, regex_pattern, base_url)
		 VALUES (?, ?, ?, ?)`,
		pattern.RepoID, pattern.Name, pattern.RegexPattern, pattern.BaseURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create issue pattern: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	pattern.ID = id

	// Fetch created_at
	err = d.QueryRow("SELECT created_at FROM issue_patterns WHERE id = ?", id).Scan(&pattern.CreatedAt)
	if err != nil {
		return fmt.Errorf("failed to fetch created_at: %w", err)
	}

	return nil
}

// GetIssuePattern retrieves an issue pattern by ID
func (d *DB) GetIssuePattern(id int64) (*models.IssuePattern, error) {
	pattern := &models.IssuePattern{}
	err := d.QueryRow(
		`SELECT id, repo_id, name, regex_pattern, base_url, created_at
		 FROM issue_patterns
		 WHERE id = ?`,
		id,
	).Scan(&pattern.ID, &pattern.RepoID, &pattern.Name, &pattern.RegexPattern, &pattern.BaseURL, &pattern.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get issue pattern: %w", err)
	}
	return pattern, nil
}

// ListIssuePatterns returns all issue patterns for a repository
func (d *DB) ListIssuePatterns(repoID int64) ([]*models.IssuePattern, error) {
	rows, err := d.Query(
		`SELECT id, repo_id, name, regex_pattern, base_url, created_at
		 FROM issue_patterns
		 WHERE repo_id = ?
		 ORDER BY created_at ASC`,
		repoID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list issue patterns: %w", err)
	}
	defer rows.Close()

	var patterns []*models.IssuePattern
	for rows.Next() {
		pattern := &models.IssuePattern{}
		if err := rows.Scan(&pattern.ID, &pattern.RepoID, &pattern.Name, &pattern.RegexPattern, &pattern.BaseURL, &pattern.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan issue pattern: %w", err)
		}
		patterns = append(patterns, pattern)
	}
	return patterns, nil
}

// DeleteIssuePattern deletes an issue pattern by ID
func (d *DB) DeleteIssuePattern(id int64) error {
	_, err := d.Exec("DELETE FROM issue_patterns WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete issue pattern: %w", err)
	}
	return nil
}

// CreateCommitIssue creates a new commit issue in the database
func (d *DB) CreateCommitIssue(ci *models.CommitIssue) error {
	result, err := d.Exec(
		`INSERT INTO commit_issues (commit_id, issue_key, issue_url)
		 VALUES (?, ?, ?)`,
		ci.CommitID, ci.IssueKey, ci.IssueURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create commit issue: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	ci.ID = id
	return nil
}

// ListCommitIssues returns all issues for a commit
func (d *DB) ListCommitIssues(commitID int64) ([]*models.CommitIssue, error) {
	rows, err := d.Query(
		`SELECT id, commit_id, issue_key, issue_url
		 FROM commit_issues
		 WHERE commit_id = ?`,
		commitID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list commit issues: %w", err)
	}
	defer rows.Close()

	var issues []*models.CommitIssue
	for rows.Next() {
		issue := &models.CommitIssue{}
		if err := rows.Scan(&issue.ID, &issue.CommitID, &issue.IssueKey, &issue.IssueURL); err != nil {
			return nil, fmt.Errorf("failed to scan commit issue: %w", err)
		}
		issues = append(issues, issue)
	}
	return issues, nil
}

// DeleteCommitIssuesByRepository deletes all commit_issues for commits belonging to a repository
func (d *DB) DeleteCommitIssuesByRepository(repoID int64) error {
	_, err := d.Exec(
		`DELETE FROM commit_issues WHERE commit_id IN (SELECT id FROM commits WHERE repo_id = ?)`,
		repoID,
	)
	if err != nil {
		return fmt.Errorf("failed to delete commit issues by repository: %w", err)
	}
	return nil
}
