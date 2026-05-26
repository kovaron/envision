package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateTag creates a new tag in the database
func (d *DB) CreateTag(tag *models.Tag) error {
	result, err := d.Exec(
		`INSERT INTO tags (repo_id, name, sha, tag_type, tagger_name, tagger_date, html_url)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		tag.RepoID, tag.Name, tag.SHA, tag.TagType, tag.TaggerName, tag.TaggerDate, tag.HTMLURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create tag: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	tag.ID = id
	return nil
}

// GetTag retrieves a tag by repository ID and name
func (d *DB) GetTag(repoID int64, name string) (*models.Tag, error) {
	tag := &models.Tag{}
	err := d.QueryRow(
		`SELECT id, repo_id, name, sha, tag_type, tagger_name, tagger_date, html_url
		 FROM tags
		 WHERE repo_id = ? AND name = ?`,
		repoID, name,
	).Scan(&tag.ID, &tag.RepoID, &tag.Name, &tag.SHA, &tag.TagType, &tag.TaggerName, &tag.TaggerDate, &tag.HTMLURL)

	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get tag: %w", err)
	}
	return tag, nil
}

// ListTags returns all tags for a repository
func (d *DB) ListTags(repoID int64) ([]*models.Tag, error) {
	rows, err := d.Query(
		`SELECT id, repo_id, name, sha, tag_type, tagger_name, tagger_date, html_url
		 FROM tags
		 WHERE repo_id = ?
		 ORDER BY name`,
		repoID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list tags: %w", err)
	}
	defer rows.Close()

	var tags []*models.Tag
	for rows.Next() {
		tag := &models.Tag{}
		if err := rows.Scan(&tag.ID, &tag.RepoID, &tag.Name, &tag.SHA, &tag.TagType, &tag.TaggerName, &tag.TaggerDate, &tag.HTMLURL); err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}
		tags = append(tags, tag)
	}
	return tags, nil
}

// UpsertTag inserts a tag or replaces it if the name already exists
func (d *DB) UpsertTag(tag *models.Tag) error {
	result, err := d.Exec(
		`INSERT INTO tags (repo_id, name, sha, tag_type, tagger_name, tagger_date, html_url)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(repo_id, name) DO UPDATE SET
		   sha = excluded.sha,
		   tag_type = excluded.tag_type,
		   tagger_name = excluded.tagger_name,
		   tagger_date = excluded.tagger_date,
		   html_url = excluded.html_url`,
		tag.RepoID, tag.Name, tag.SHA, tag.TagType, tag.TaggerName, tag.TaggerDate, tag.HTMLURL,
	)
	if err != nil {
		return fmt.Errorf("failed to upsert tag: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	tag.ID = id
	return nil
}

// GetTagBySHA retrieves a tag by repository ID and SHA
func (d *DB) GetTagBySHA(repoID int64, sha string) (*models.Tag, error) {
	tag := &models.Tag{}
	err := d.QueryRow(
		`SELECT id, repo_id, name, sha, tag_type, tagger_name, tagger_date, html_url
		 FROM tags
		 WHERE repo_id = ? AND sha = ?`,
		repoID, sha,
	).Scan(&tag.ID, &tag.RepoID, &tag.Name, &tag.SHA, &tag.TagType, &tag.TaggerName, &tag.TaggerDate, &tag.HTMLURL)

	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get tag by SHA: %w", err)
	}
	return tag, nil
}
