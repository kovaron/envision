package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"go-github-tracker/internal/models"
)

// GitHubWebhookPayload represents the incoming webhook
type GitHubWebhookPayload struct {
	DeploymentStatus struct {
		State       string `json:"state"`
		Environment string `json:"environment"` // format: "app-environment" e.g. "frontend-production"
	} `json:"deployment_status"`
	Deployment struct {
		SHA         string `json:"sha"`
		Environment string `json:"environment"`
	} `json:"deployment"`
	Repository struct {
		FullName string `json:"full_name"` // "owner/repo"
	} `json:"repository"`
}

// HandleGitHubWebhook processes GitHub deployment_status webhooks
func (h *Handler) HandleGitHubWebhook(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Check Content-Type
	contentType := r.Header.Get("Content-Type")
	if contentType != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return
	}

	// Decode the webhook payload
	var payload GitHubWebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, fmt.Sprintf("Failed to decode JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Only process successful deployments
	if payload.DeploymentStatus.State != "success" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ignored",
			"message": fmt.Sprintf("Ignoring non-success state: %s", payload.DeploymentStatus.State),
		})
		return
	}

	// Parse repository owner/name from full_name
	repoParts := strings.Split(payload.Repository.FullName, "/")
	if len(repoParts) != 2 {
		http.Error(w, fmt.Sprintf("Invalid repository full_name format: %s", payload.Repository.FullName), http.StatusBadRequest)
		return
	}
	repoOwner := repoParts[0]
	repoName := repoParts[1]

	// Parse app name and environment name from deployment.environment
	envParts := strings.SplitN(payload.Deployment.Environment, "-", 2)
	if len(envParts) != 2 {
		http.Error(w, fmt.Sprintf("Invalid environment format (expected 'app-environment'): %s", payload.Deployment.Environment), http.StatusBadRequest)
		return
	}
	appName := envParts[0]
	envName := envParts[1]

	// Find matching repository in DB
	repo, err := h.db.GetRepositoryByOwnerAndName(repoOwner, repoName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}
	if repo == nil {
		http.Error(w, fmt.Sprintf("Repository not found: %s/%s", repoOwner, repoName), http.StatusNotFound)
		return
	}

	// Find matching app in DB
	app, err := h.db.GetAppByName(repo.ID, appName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}
	if app == nil {
		http.Error(w, fmt.Sprintf("App not found: %s in repository %s/%s", appName, repoOwner, repoName), http.StatusNotFound)
		return
	}

	// Find matching environment in DB
	environment, err := h.db.GetEnvironmentByName(repo.ID, envName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}
	if environment == nil {
		http.Error(w, fmt.Sprintf("Environment not found: %s in repository %s/%s", envName, repoOwner, repoName), http.StatusNotFound)
		return
	}

	// Find app_environment for this app+environment combo
	appEnv, err := h.db.GetAppEnvironmentByAppAndEnv(app.ID, environment.ID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Database error: %v", err), http.StatusInternalServerError)
		return
	}
	if appEnv == nil {
		http.Error(w, fmt.Sprintf("App environment configuration not found for app '%s' in environment '%s'", appName, envName), http.StatusNotFound)
		return
	}

	// Record deployment event with detection_method="webhook"
	event := &models.DeploymentEvent{
		AppEnvironmentID: appEnv.ID,
		SHA:              payload.Deployment.SHA,
		DetectionMethod:  "webhook",
	}
	if err := h.db.RecordDeploymentEvent(event); err != nil {
		http.Error(w, fmt.Sprintf("Failed to record deployment event: %v", err), http.StatusInternalServerError)
		return
	}

	// Return 200 OK with JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Deployment event recorded",
		"event": map[string]interface{}{
			"id":                 event.ID,
			"app":                appName,
			"environment":        envName,
			"sha":                payload.Deployment.SHA,
			"detection_method":   "webhook",
			"app_environment_id": appEnv.ID,
		},
	})
}
