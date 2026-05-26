package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateAppEnvironment inserts a new app environment config and sets the ID
func (d *DB) CreateAppEnvironment(appEnv *models.AppEnvironment) error {
	result, err := d.Exec(
		"INSERT INTO app_environments (app_id, environment_id, version_url, json_path) VALUES (?, ?, ?, ?)",
		appEnv.AppID, appEnv.EnvironmentID, appEnv.VersionURL, appEnv.JSONPath,
	)
	if err != nil {
		return fmt.Errorf("failed to create app environment: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	appEnv.ID = id
	return nil
}

// ListAppEnvironmentsByApp returns all environment configs for an app
func (d *DB) ListAppEnvironmentsByApp(appID int64) ([]models.AppEnvironment, error) {
	rows, err := d.Query(
		`SELECT ae.id, ae.app_id, ae.environment_id, ae.version_url, ae.json_path
		 FROM app_environments ae
		 JOIN environments e ON ae.environment_id = e.id
		 WHERE ae.app_id = ?
		 ORDER BY e.display_order`,
		appID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list app environments: %w", err)
	}
	defer rows.Close()

	var appEnvs []models.AppEnvironment
	for rows.Next() {
		var appEnv models.AppEnvironment
		if err := rows.Scan(&appEnv.ID, &appEnv.AppID, &appEnv.EnvironmentID, &appEnv.VersionURL, &appEnv.JSONPath); err != nil {
			return nil, fmt.Errorf("failed to scan app environment: %w", err)
		}
		appEnvs = append(appEnvs, appEnv)
	}
	return appEnvs, nil
}

// UpdateAppEnvironment updates an existing app environment config
func (d *DB) UpdateAppEnvironment(appEnv *models.AppEnvironment) error {
	_, err := d.Exec(
		"UPDATE app_environments SET version_url = ?, json_path = ? WHERE id = ?",
		appEnv.VersionURL, appEnv.JSONPath, appEnv.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update app environment: %w", err)
	}
	return nil
}

// GetAppEnvironmentByAppAndEnv fetches an app environment by app ID and environment ID
func (d *DB) GetAppEnvironmentByAppAndEnv(appID, envID int64) (*models.AppEnvironment, error) {
	appEnv := &models.AppEnvironment{}
	err := d.QueryRow(
		"SELECT id, app_id, environment_id, version_url, json_path FROM app_environments WHERE app_id = ? AND environment_id = ?",
		appID, envID,
	).Scan(&appEnv.ID, &appEnv.AppID, &appEnv.EnvironmentID, &appEnv.VersionURL, &appEnv.JSONPath)

	if err == sql.ErrNoRows {
		return nil, nil // No app environment config
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get app environment: %w", err)
	}
	return appEnv, nil
}

// DeleteAppEnvironment removes an app environment config by ID
func (d *DB) DeleteAppEnvironment(id int64) error {
	_, err := d.Exec("DELETE FROM app_environments WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete app environment: %w", err)
	}
	return nil
}

// ListAllAppEnvironments returns all app environment configs across all apps
func (d *DB) ListAllAppEnvironments() ([]models.AppEnvironment, error) {
	rows, err := d.Query(
		`SELECT id, app_id, environment_id, version_url, json_path
		 FROM app_environments
		 ORDER BY id`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list all app environments: %w", err)
	}
	defer rows.Close()

	var appEnvs []models.AppEnvironment
	for rows.Next() {
		var appEnv models.AppEnvironment
		if err := rows.Scan(&appEnv.ID, &appEnv.AppID, &appEnv.EnvironmentID, &appEnv.VersionURL, &appEnv.JSONPath); err != nil {
			return nil, fmt.Errorf("failed to scan app environment: %w", err)
		}
		appEnvs = append(appEnvs, appEnv)
	}
	return appEnvs, nil
}
