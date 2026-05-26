package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-github-tracker/internal/models"
)

func TestGitHubWebhook_Success(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "myorg", RepoName: "myapp"}
	database.CreateRepository(repo)

	// Create environment
	env := &models.Environment{RepositoryID: repo.ID, Name: "production", DisplayOrder: 1}
	database.CreateEnvironment(env)

	// Create app
	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	// Create app environment
	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    "http://example.com/version",
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	// Create webhook payload for successful deployment
	payload := `{
		"deployment_status": {
			"state": "success",
			"environment": "frontend-production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "frontend-production"
		},
		"repository": {
			"full_name": "myorg/myapp"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// Verify response
	body := w.Body.String()
	if !strings.Contains(body, `"status":"success"`) {
		t.Errorf("expected success status in response, got: %s", body)
	}
	if !strings.Contains(body, "Deployment event recorded") {
		t.Errorf("expected success message in response, got: %s", body)
	}

	// Verify deployment event was created
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Errorf("expected 1 deployment event, got %d", len(events))
	}

	if len(events) > 0 {
		if events[0].SHA != "abc123def456" {
			t.Errorf("expected SHA 'abc123def456', got '%s'", events[0].SHA)
		}
		if events[0].DetectionMethod != "webhook" {
			t.Errorf("expected detection_method 'webhook', got '%s'", events[0].DetectionMethod)
		}
		if events[0].AppEnvironmentID != appEnv.ID {
			t.Errorf("expected app_environment_id %d, got %d", appEnv.ID, events[0].AppEnvironmentID)
		}
	}
}

func TestGitHubWebhook_IgnoreNonSuccess(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "myorg", RepoName: "myapp"}
	database.CreateRepository(repo)

	// Create webhook payload with non-success state
	payload := `{
		"deployment_status": {
			"state": "pending",
			"environment": "frontend-production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "frontend-production"
		},
		"repository": {
			"full_name": "myorg/myapp"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// Verify response indicates it was ignored
	body := w.Body.String()
	if !strings.Contains(body, `"status":"ignored"`) {
		t.Errorf("expected ignored status in response, got: %s", body)
	}
	if !strings.Contains(body, "Ignoring non-success state") {
		t.Errorf("expected ignored message in response, got: %s", body)
	}

	// Verify no deployment event was created
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 0 {
		t.Errorf("expected 0 deployment events for non-success state, got %d", len(events))
	}
}

func TestGitHubWebhook_RepoNotFound(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create webhook payload for non-existent repository
	payload := `{
		"deployment_status": {
			"state": "success",
			"environment": "frontend-production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "frontend-production"
		},
		"repository": {
			"full_name": "unknown/repo"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}

	// Verify error message
	body := w.Body.String()
	if !strings.Contains(body, "Repository not found") {
		t.Errorf("expected 'Repository not found' in response, got: %s", body)
	}
}

func TestGitHubWebhook_MethodNotAllowed(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Try GET request
	req := httptest.NewRequest(http.MethodGet, "/webhook/github", nil)
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405, got %d", w.Code)
	}
}

func TestGitHubWebhook_InvalidContentType(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	payload := `{"test": "data"}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "text/plain")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusUnsupportedMediaType {
		t.Errorf("expected status 415, got %d", w.Code)
	}
}

func TestGitHubWebhook_InvalidJSON(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	payload := `{invalid json`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}

func TestGitHubWebhook_InvalidEnvironmentFormat(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "myorg", RepoName: "myapp"}
	database.CreateRepository(repo)

	// Create webhook payload with invalid environment format (no dash)
	payload := `{
		"deployment_status": {
			"state": "success",
			"environment": "production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "production"
		},
		"repository": {
			"full_name": "myorg/myapp"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "Invalid environment format") {
		t.Errorf("expected 'Invalid environment format' error, got: %s", body)
	}
}

func TestGitHubWebhook_AppNotFound(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository but not the app
	repo := &models.Repository{RepoOwner: "myorg", RepoName: "myapp"}
	database.CreateRepository(repo)

	// Create webhook payload
	payload := `{
		"deployment_status": {
			"state": "success",
			"environment": "frontend-production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "frontend-production"
		},
		"repository": {
			"full_name": "myorg/myapp"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "App not found") {
		t.Errorf("expected 'App not found' error, got: %s", body)
	}
}

func TestGitHubWebhook_EnvironmentNotFound(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository and app but not environment
	repo := &models.Repository{RepoOwner: "myorg", RepoName: "myapp"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	// Create webhook payload
	payload := `{
		"deployment_status": {
			"state": "success",
			"environment": "frontend-production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "frontend-production"
		},
		"repository": {
			"full_name": "myorg/myapp"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "Environment not found") {
		t.Errorf("expected 'Environment not found' error, got: %s", body)
	}
}

func TestGitHubWebhook_AppEnvironmentNotFound(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository, app, and environment but not app_environment
	repo := &models.Repository{RepoOwner: "myorg", RepoName: "myapp"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "production", DisplayOrder: 1}
	database.CreateEnvironment(env)

	// Create webhook payload
	payload := `{
		"deployment_status": {
			"state": "success",
			"environment": "frontend-production"
		},
		"deployment": {
			"sha": "abc123def456",
			"environment": "frontend-production"
		},
		"repository": {
			"full_name": "myorg/myapp"
		}
	}`

	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "App environment configuration not found") {
		t.Errorf("expected 'App environment configuration not found' error, got: %s", body)
	}
}
