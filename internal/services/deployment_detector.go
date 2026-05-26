package services

import (
	"fmt"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

// DetectionResult holds the result of a deployment check
type DetectionResult struct {
	AppEnvironmentID int64
	CurrentSHA       string
	PreviousSHA      string
	Changed          bool
	Error            string
}

// DeploymentDetector checks for deployment changes and records events
type DeploymentDetector struct {
	db      *db.DB
	fetcher *VersionFetcher
}

// NewDeploymentDetector creates a new detector
func NewDeploymentDetector(database *db.DB, fetcher *VersionFetcher) *DeploymentDetector {
	return &DeploymentDetector{
		db:      database,
		fetcher: fetcher,
	}
}

// CheckAndRecord checks for deployment changes and records if changed
func (d *DeploymentDetector) CheckAndRecord(appEnvID int64, method string) (*DetectionResult, error) {
	result := &DetectionResult{
		AppEnvironmentID: appEnvID,
	}

	// Get app environment config
	appEnvs, err := d.getAppEnvironment(appEnvID)
	if err != nil {
		return nil, fmt.Errorf("failed to get app environment: %w", err)
	}

	// Fetch current SHA
	sha, err := d.fetcher.FetchVersion(appEnvs.VersionURL, appEnvs.JSONPath)
	if err != nil {
		result.Error = err.Error()
		return result, nil
	}
	result.CurrentSHA = sha

	// Get previous deployment
	prev, err := d.db.GetLatestDeploymentEvent(appEnvID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest deployment: %w", err)
	}

	if prev != nil {
		result.PreviousSHA = prev.SHA
	}

	// Check if changed
	if prev == nil || prev.SHA != sha {
		result.Changed = true

		// Record new event
		event := &models.DeploymentEvent{
			AppEnvironmentID: appEnvID,
			SHA:              sha,
			DetectionMethod:  method,
		}
		if err := d.db.RecordDeploymentEvent(event); err != nil {
			return nil, fmt.Errorf("failed to record deployment event: %w", err)
		}
	}

	return result, nil
}

// getAppEnvironment is a helper to get app environment by ID
func (d *DeploymentDetector) getAppEnvironment(id int64) (*models.AppEnvironment, error) {
	// We need to add a GetAppEnvironment method to db
	// For now, query directly
	var appEnv models.AppEnvironment
	err := d.db.QueryRow(
		"SELECT id, app_id, environment_id, version_url, json_path FROM app_environments WHERE id = ?",
		id,
	).Scan(&appEnv.ID, &appEnv.AppID, &appEnv.EnvironmentID, &appEnv.VersionURL, &appEnv.JSONPath)
	if err != nil {
		return nil, err
	}
	return &appEnv, nil
}
