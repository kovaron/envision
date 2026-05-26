package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateApp inserts a new app and sets the ID
func (d *DB) CreateApp(app *models.App) error {
	result, err := d.Exec(
		"INSERT INTO apps (repository_id, name) VALUES (?, ?)",
		app.RepositoryID, app.Name,
	)
	if err != nil {
		return fmt.Errorf("failed to create app: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	app.ID = id
	return nil
}

// GetApp fetches an app by ID
func (d *DB) GetApp(id int64) (*models.App, error) {
	app := &models.App{}
	err := d.QueryRow(
		"SELECT id, repository_id, name, created_at FROM apps WHERE id = ?",
		id,
	).Scan(&app.ID, &app.RepositoryID, &app.Name, &app.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("app not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get app: %w", err)
	}
	return app, nil
}

// ListAppsByRepository returns all apps for a repository
func (d *DB) ListAppsByRepository(repoID int64) ([]models.App, error) {
	rows, err := d.Query(
		"SELECT id, repository_id, name, created_at FROM apps WHERE repository_id = ? ORDER BY name",
		repoID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list apps: %w", err)
	}
	defer rows.Close()

	var apps []models.App
	for rows.Next() {
		var app models.App
		if err := rows.Scan(&app.ID, &app.RepositoryID, &app.Name, &app.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan app: %w", err)
		}
		apps = append(apps, app)
	}
	return apps, nil
}

// DeleteApp removes an app by ID
func (d *DB) DeleteApp(id int64) error {
	_, err := d.Exec("DELETE FROM apps WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete app: %w", err)
	}
	return nil
}

// GetAppByName fetches an app by repository ID and name
func (d *DB) GetAppByName(repoID int64, name string) (*models.App, error) {
	app := &models.App{}
	err := d.QueryRow(
		"SELECT id, repository_id, name, created_at FROM apps WHERE repository_id = ? AND name = ?",
		repoID, name,
	).Scan(&app.ID, &app.RepositoryID, &app.Name, &app.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, nil // App not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get app: %w", err)
	}
	return app, nil
}
