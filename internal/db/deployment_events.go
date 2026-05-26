package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// RecordDeploymentEvent inserts a new deployment event
func (d *DB) RecordDeploymentEvent(event *models.DeploymentEvent) error {
	result, err := d.Exec(
		"INSERT INTO deployment_events (app_environment_id, sha, detection_method) VALUES (?, ?, ?)",
		event.AppEnvironmentID, event.SHA, event.DetectionMethod,
	)
	if err != nil {
		return fmt.Errorf("failed to record deployment event: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	event.ID = id
	return nil
}

// GetLatestDeploymentEvent returns the most recent deployment event for an app environment
func (d *DB) GetLatestDeploymentEvent(appEnvID int64) (*models.DeploymentEvent, error) {
	event := &models.DeploymentEvent{}
	err := d.QueryRow(
		`SELECT id, app_environment_id, sha, detected_at, detection_method
		 FROM deployment_events
		 WHERE app_environment_id = ?
		 ORDER BY detected_at DESC
		 LIMIT 1`,
		appEnvID,
	).Scan(&event.ID, &event.AppEnvironmentID, &event.SHA, &event.DetectedAt, &event.DetectionMethod)

	if err == sql.ErrNoRows {
		return nil, nil // No deployment yet
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get latest deployment event: %w", err)
	}
	return event, nil
}

// ListDeploymentEventsByRepository returns deployment events for a repository with pagination
func (d *DB) ListDeploymentEventsByRepository(repoID int64, limit, offset int) ([]models.DeploymentEvent, error) {
	rows, err := d.Query(
		`SELECT de.id, de.app_environment_id, de.sha, de.detected_at, de.detection_method
		 FROM deployment_events de
		 JOIN app_environments ae ON de.app_environment_id = ae.id
		 JOIN apps a ON ae.app_id = a.id
		 WHERE a.repository_id = ?
		 ORDER BY de.detected_at DESC
		 LIMIT ? OFFSET ?`,
		repoID, limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list deployment events: %w", err)
	}
	defer rows.Close()

	var events []models.DeploymentEvent
	for rows.Next() {
		var event models.DeploymentEvent
		if err := rows.Scan(&event.ID, &event.AppEnvironmentID, &event.SHA, &event.DetectedAt, &event.DetectionMethod); err != nil {
			return nil, fmt.Errorf("failed to scan deployment event: %w", err)
		}
		events = append(events, event)
	}
	return events, nil
}
