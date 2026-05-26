package integration

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/handlers"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/services"
)

// setupTestApp creates a test database and handler for integration tests
func setupTestApp(t *testing.T) (*handlers.Handler, *db.DB) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	handler := handlers.NewHandler(database, "/Users/kovaron/projects/git-env-visualizer/untitled/templates")
	return handler, database
}

// TestFullWorkflow tests the complete application workflow from repository creation to viewing deployments
func TestFullWorkflow(t *testing.T) {
	handler, database := setupTestApp(t)
	defer database.Close()

	// Step 1: Create a repository via POST /
	t.Log("Step 1: Creating repository")
	form := url.Values{}
	form.Add("repo_owner", "test-org")
	form.Add("repo_name", "test-app")

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	handler.HandleIndex(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect (303), got %d", w.Code)
	}

	// Verify repository was created
	repos, _ := database.ListRepositories()
	if len(repos) != 1 {
		t.Fatalf("expected 1 repository, got %d", len(repos))
	}
	repo := repos[0]
	if repo.RepoOwner != "test-org" || repo.RepoName != "test-app" {
		t.Errorf("unexpected repository: %s/%s", repo.RepoOwner, repo.RepoName)
	}

	// Step 2: Add an environment via POST /repo/{id}/settings
	t.Log("Step 2: Adding environment")
	form = url.Values{}
	form.Add("action", "add_environment")
	form.Add("env_name", "production")
	form.Add("env_order", "10")

	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d/settings", repo.ID), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()

	handler.HandleRepositorySettings(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect (303), got %d", w.Code)
	}

	// Verify environment was created
	envs, _ := database.ListEnvironmentsByRepository(repo.ID)
	if len(envs) != 1 {
		t.Fatalf("expected 1 environment, got %d", len(envs))
	}
	env := envs[0]
	if env.Name != "production" {
		t.Errorf("unexpected environment name: %s", env.Name)
	}

	// Step 3: Add an app with version URL via POST /repo/{id}/settings
	t.Log("Step 3: Adding app with version URL")

	// Create a mock version server that returns a version
	mockVersionServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"version": "v1.2.3", "commit": "abc123def456"}`))
	}))
	defer mockVersionServer.Close()

	form = url.Values{}
	form.Add("action", "add_app")
	form.Add("app_name", "backend-api")
	form.Add(fmt.Sprintf("url_%d", env.ID), mockVersionServer.URL)
	form.Add(fmt.Sprintf("jsonpath_%d", env.ID), "$.commit")

	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d/settings", repo.ID), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w = httptest.NewRecorder()

	handler.HandleRepositorySettings(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect (303), got %d", w.Code)
	}

	// Verify app was created
	apps, _ := database.ListAppsByRepository(repo.ID)
	if len(apps) != 1 {
		t.Fatalf("expected 1 app, got %d", len(apps))
	}
	app := apps[0]
	if app.Name != "backend-api" {
		t.Errorf("unexpected app name: %s", app.Name)
	}

	// Verify app environment was created
	appEnvs, _ := database.ListAppEnvironmentsByApp(app.ID)
	if len(appEnvs) != 1 {
		t.Fatalf("expected 1 app environment, got %d", len(appEnvs))
	}
	appEnv := appEnvs[0]
	if appEnv.VersionURL != mockVersionServer.URL {
		t.Errorf("unexpected version URL: %s", appEnv.VersionURL)
	}
	if appEnv.JSONPath != "$.commit" {
		t.Errorf("unexpected JSON path: %s", appEnv.JSONPath)
	}

	// Step 4: Trigger manual refresh via POST /repo/{id}
	t.Log("Step 4: Triggering manual refresh")
	req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w = httptest.NewRecorder()

	handler.HandleRefresh(w, req)

	if w.Code != http.StatusSeeOther {
		t.Fatalf("expected redirect (303), got %d", w.Code)
	}

	// Step 5: Verify deployment event was recorded
	t.Log("Step 5: Verifying deployment event was recorded")
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Fatalf("expected 1 deployment event, got %d", len(events))
	}
	event := events[0]
	if event.SHA != "abc123def456" {
		t.Errorf("unexpected SHA: %s", event.SHA)
	}
	if event.DetectionMethod != "manual" {
		t.Errorf("unexpected detection method: %s", event.DetectionMethod)
	}
	if event.AppEnvironmentID != appEnv.ID {
		t.Errorf("unexpected app environment ID: %d", event.AppEnvironmentID)
	}

	// Step 6: View matrix via GET /repo/{id}
	t.Log("Step 6: Viewing deployment matrix")
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w = httptest.NewRecorder()

	handler.HandleRepositoryView(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test-org/test-app") {
		t.Error("expected response to contain repository name")
	}
	if !strings.Contains(body, "backend-api") {
		t.Error("expected response to contain app name")
	}
	if !strings.Contains(body, "production") {
		t.Error("expected response to contain environment name")
	}
	if !strings.Contains(body, "abc123def456") {
		t.Error("expected response to contain deployed SHA")
	}

	// Step 7: Check timeline shows the deployment
	t.Log("Step 7: Verifying timeline shows deployment")
	if !strings.Contains(body, "Fetching Timeline") {
		t.Error("expected response to contain fetching timeline")
	}
	if !strings.Contains(body, "manual") {
		t.Error("expected timeline to show manual detection method")
	}
}

// TestWebhookFlow tests the webhook integration flow
func TestWebhookFlow(t *testing.T) {
	handler, database := setupTestApp(t)
	defer database.Close()

	// Step 1: Set up repository, app, environment, app_environment
	t.Log("Step 1: Setting up test data")
	repo := &models.Repository{RepoOwner: "webhook-org", RepoName: "webhook-app"}
	database.CreateRepository(repo)

	env := &models.Environment{RepositoryID: repo.ID, Name: "staging", DisplayOrder: 1}
	database.CreateEnvironment(env)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    "http://example.com/version",
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	// Step 2: Send GitHub webhook
	t.Log("Step 2: Sending GitHub webhook")
	webhookPayload := map[string]interface{}{
		"deployment_status": map[string]interface{}{
			"state":       "success",
			"environment": "frontend-staging",
		},
		"deployment": map[string]interface{}{
			"sha":         "webhook123abc456",
			"environment": "frontend-staging",
		},
		"repository": map[string]interface{}{
			"full_name": "webhook-org/webhook-app",
		},
	}

	payloadBytes, _ := json.Marshal(webhookPayload)
	req := httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(string(payloadBytes)))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	handler.HandleGitHubWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	// Verify response
	var response map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &response)
	if response["status"] != "success" {
		t.Errorf("expected success status, got: %v", response)
	}

	// Step 3: Verify deployment event recorded with method="webhook"
	t.Log("Step 3: Verifying deployment event was recorded with webhook method")
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Fatalf("expected 1 deployment event, got %d", len(events))
	}

	event := events[0]
	if event.SHA != "webhook123abc456" {
		t.Errorf("expected SHA 'webhook123abc456', got '%s'", event.SHA)
	}
	if event.DetectionMethod != "webhook" {
		t.Errorf("expected detection method 'webhook', got '%s'", event.DetectionMethod)
	}
	if event.AppEnvironmentID != appEnv.ID {
		t.Errorf("expected app environment ID %d, got %d", appEnv.ID, event.AppEnvironmentID)
	}

	// Verify we can view it in the repository view
	t.Log("Step 4: Verifying webhook event appears in repository view")
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w = httptest.NewRecorder()

	handler.HandleRepositoryView(w, req)

	body := w.Body.String()
	if !strings.Contains(body, "webhook123abc456") {
		t.Error("expected repository view to contain webhook SHA")
	}
	if !strings.Contains(body, "webhook") {
		t.Error("expected repository view to show webhook detection method")
	}
}

// TestPollerIntegration tests the poller service integration
func TestPollerIntegration(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Step 1: Set up repository with app_environment pointing to mock server
	t.Log("Step 1: Setting up test data with mock server")

	// Track how many times the version endpoint is called
	callCount := 0
	mockVersionServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		// Return different SHAs for each call to simulate deployments
		sha := fmt.Sprintf("poll%d%d%d", callCount, callCount, callCount)
		w.Write([]byte(fmt.Sprintf(`{"commit": "%s"}`, sha)))
	}))
	defer mockVersionServer.Close()

	repo := &models.Repository{RepoOwner: "poller-org", RepoName: "poller-app"}
	database.CreateRepository(repo)

	env := &models.Environment{RepositoryID: repo.ID, Name: "dev", DisplayOrder: 1}
	database.CreateEnvironment(env)

	app := &models.App{RepositoryID: repo.ID, Name: "worker"}
	database.CreateApp(app)

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    mockVersionServer.URL,
		JSONPath:      "$.commit",
	}
	database.CreateAppEnvironment(appEnv)

	// Step 2: Start poller with short interval
	t.Log("Step 2: Starting poller with 100ms interval")
	fetcher := services.NewVersionFetcher()
	detector := services.NewDeploymentDetector(database, fetcher)
	poller := services.NewPoller(database, detector, 100*time.Millisecond)

	poller.Start()

	// Step 3: Wait for poll cycle
	t.Log("Step 3: Waiting for poll cycles")
	time.Sleep(350 * time.Millisecond) // Allow for multiple poll cycles

	// Step 4: Stop poller
	t.Log("Step 4: Stopping poller")
	poller.Stop()

	// Step 5: Verify deployment event recorded with method="poll"
	t.Log("Step 5: Verifying deployment events were recorded")
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)

	// We should have at least 1 event (could have more depending on timing)
	if len(events) < 1 {
		t.Fatalf("expected at least 1 deployment event, got %d", len(events))
	}

	// Check the first event
	event := events[0]
	if event.DetectionMethod != "poll" {
		t.Errorf("expected detection method 'poll', got '%s'", event.DetectionMethod)
	}
	if event.AppEnvironmentID != appEnv.ID {
		t.Errorf("expected app environment ID %d, got %d", appEnv.ID, event.AppEnvironmentID)
	}

	// Verify SHA format
	if !strings.HasPrefix(event.SHA, "poll") {
		t.Errorf("expected SHA to start with 'poll', got '%s'", event.SHA)
	}

	// Verify mock server was actually called
	if callCount < 1 {
		t.Errorf("expected mock server to be called at least once, got %d calls", callCount)
	}

	t.Logf("Poller made %d version checks and recorded %d deployment events", callCount, len(events))
}

// TestMultipleAppsAndEnvironments tests a complex scenario with multiple apps and environments
func TestMultipleAppsAndEnvironments(t *testing.T) {
	handler, database := setupTestApp(t)
	defer database.Close()

	// Create repository
	t.Log("Creating repository with multiple apps and environments")
	repo := &models.Repository{RepoOwner: "multi-org", RepoName: "multi-app"}
	database.CreateRepository(repo)

	// Create multiple environments
	envDev := &models.Environment{RepositoryID: repo.ID, Name: "dev", DisplayOrder: 1}
	envStaging := &models.Environment{RepositoryID: repo.ID, Name: "staging", DisplayOrder: 2}
	envProd := &models.Environment{RepositoryID: repo.ID, Name: "production", DisplayOrder: 3}
	database.CreateEnvironment(envDev)
	database.CreateEnvironment(envStaging)
	database.CreateEnvironment(envProd)

	// Create multiple apps
	appAPI := &models.App{RepositoryID: repo.ID, Name: "api"}
	appWeb := &models.App{RepositoryID: repo.ID, Name: "web"}
	appWorker := &models.App{RepositoryID: repo.ID, Name: "worker"}
	database.CreateApp(appAPI)
	database.CreateApp(appWeb)
	database.CreateApp(appWorker)

	// Create mock servers for different versions
	mockAPIServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"sha": "api-sha-123"}`))
	}))
	defer mockAPIServer.Close()

	mockWebServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version": {"commit": "web-sha-456"}}`))
	}))
	defer mockWebServer.Close()

	// Create app environments for API in all environments
	database.CreateAppEnvironment(&models.AppEnvironment{
		AppID:         appAPI.ID,
		EnvironmentID: envDev.ID,
		VersionURL:    mockAPIServer.URL,
		JSONPath:      "$.sha",
	})
	database.CreateAppEnvironment(&models.AppEnvironment{
		AppID:         appAPI.ID,
		EnvironmentID: envStaging.ID,
		VersionURL:    mockAPIServer.URL,
		JSONPath:      "$.sha",
	})
	database.CreateAppEnvironment(&models.AppEnvironment{
		AppID:         appAPI.ID,
		EnvironmentID: envProd.ID,
		VersionURL:    mockAPIServer.URL,
		JSONPath:      "$.sha",
	})

	// Create app environments for Web only in dev and staging
	database.CreateAppEnvironment(&models.AppEnvironment{
		AppID:         appWeb.ID,
		EnvironmentID: envDev.ID,
		VersionURL:    mockWebServer.URL,
		JSONPath:      "$.version.commit",
	})
	database.CreateAppEnvironment(&models.AppEnvironment{
		AppID:         appWeb.ID,
		EnvironmentID: envStaging.ID,
		VersionURL:    mockWebServer.URL,
		JSONPath:      "$.version.commit",
	})

	// Trigger manual refresh
	t.Log("Triggering manual refresh")
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w := httptest.NewRecorder()
	handler.HandleRefresh(w, req)

	// Verify deployment events were recorded
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 20, 0)

	// Should have 5 events (3 for API + 2 for Web)
	if len(events) != 5 {
		t.Fatalf("expected 5 deployment events, got %d", len(events))
	}

	// Count events by SHA
	apiCount := 0
	webCount := 0
	for _, event := range events {
		if event.SHA == "api-sha-123" {
			apiCount++
		} else if event.SHA == "web-sha-456" {
			webCount++
		}
	}

	if apiCount != 3 {
		t.Errorf("expected 3 API deployment events, got %d", apiCount)
	}
	if webCount != 2 {
		t.Errorf("expected 2 Web deployment events, got %d", webCount)
	}

	// Verify matrix view shows all data correctly
	t.Log("Verifying deployment matrix view")
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w = httptest.NewRecorder()
	handler.HandleRepositoryView(w, req)

	body := w.Body.String()
	if !strings.Contains(body, "api") {
		t.Error("expected matrix to contain API app")
	}
	if !strings.Contains(body, "web") {
		t.Error("expected matrix to contain Web app")
	}
	if !strings.Contains(body, "worker") {
		t.Error("expected matrix to contain Worker app")
	}
	if !strings.Contains(body, "dev") {
		t.Error("expected matrix to contain dev environment")
	}
	if !strings.Contains(body, "staging") {
		t.Error("expected matrix to contain staging environment")
	}
	if !strings.Contains(body, "production") {
		t.Error("expected matrix to contain production environment")
	}
	if !strings.Contains(body, "api-sha-123") {
		t.Error("expected matrix to contain API SHA")
	}
	if !strings.Contains(body, "web-sha-456") {
		t.Error("expected matrix to contain Web SHA")
	}
}

// TestEndToEndWithDifferentDetectionMethods tests all three detection methods in one flow
func TestEndToEndWithDifferentDetectionMethods(t *testing.T) {
	handler, database := setupTestApp(t)
	defer database.Close()

	// Set up repository
	t.Log("Setting up repository")
	repo := &models.Repository{RepoOwner: "e2e-org", RepoName: "e2e-app"}
	database.CreateRepository(repo)

	env := &models.Environment{RepositoryID: repo.ID, Name: "production", DisplayOrder: 1}
	database.CreateEnvironment(env)

	app := &models.App{RepositoryID: repo.ID, Name: "service"}
	database.CreateApp(app)

	// Create mock version server
	currentSHA := "initial-sha-000"
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fmt.Sprintf(`{"commit": "%s"}`, currentSHA)))
	}))
	defer mockServer.Close()

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    mockServer.URL,
		JSONPath:      "$.commit",
	}
	database.CreateAppEnvironment(appEnv)

	// Method 1: Manual refresh
	t.Log("Testing manual detection method")
	currentSHA = "manual-sha-111"
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w := httptest.NewRecorder()
	handler.HandleRefresh(w, req)

	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 || events[0].DetectionMethod != "manual" || events[0].SHA != "manual-sha-111" {
		t.Errorf("manual detection failed: got %d events", len(events))
	}

	// Method 2: Webhook
	t.Log("Testing webhook detection method")
	webhookPayload := map[string]interface{}{
		"deployment_status": map[string]interface{}{
			"state":       "success",
			"environment": "service-production",
		},
		"deployment": map[string]interface{}{
			"sha":         "webhook-sha-222",
			"environment": "service-production",
		},
		"repository": map[string]interface{}{
			"full_name": "e2e-org/e2e-app",
		},
	}

	payloadBytes, _ := json.Marshal(webhookPayload)
	req = httptest.NewRequest(http.MethodPost, "/webhook/github", strings.NewReader(string(payloadBytes)))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	handler.HandleGitHubWebhook(w, req)

	events, _ = database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	webhookFound := false
	for _, event := range events {
		if event.DetectionMethod == "webhook" && event.SHA == "webhook-sha-222" {
			webhookFound = true
			break
		}
	}
	if !webhookFound {
		t.Error("webhook detection failed")
	}

	// Method 3: Poller
	t.Log("Testing poll detection method")
	currentSHA = "poll-sha-333"

	fetcher := services.NewVersionFetcher()
	detector := services.NewDeploymentDetector(database, fetcher)
	poller := services.NewPoller(database, detector, 100*time.Millisecond)

	poller.Start()
	time.Sleep(250 * time.Millisecond)
	poller.Stop()

	events, _ = database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	pollFound := false
	for _, event := range events {
		if event.DetectionMethod == "poll" && event.SHA == "poll-sha-333" {
			pollFound = true
			break
		}
	}
	if !pollFound {
		t.Error("poll detection failed")
	}

	// Verify all three methods are in the timeline
	t.Log("Verifying all detection methods appear in timeline")
	req = httptest.NewRequest(http.MethodGet, fmt.Sprintf("/repo/%d", repo.ID), nil)
	w = httptest.NewRecorder()
	handler.HandleRepositoryView(w, req)

	body := w.Body.String()
	if !strings.Contains(body, "manual") {
		t.Error("timeline missing manual detection method")
	}
	if !strings.Contains(body, "webhook") {
		t.Error("timeline missing webhook detection method")
	}
	if !strings.Contains(body, "poll") {
		t.Error("timeline missing poll detection method")
	}
	if !strings.Contains(body, "manual-sha-111") {
		t.Error("timeline missing manual SHA")
	}
	if !strings.Contains(body, "webhook-sha-222") {
		t.Error("timeline missing webhook SHA")
	}
	if !strings.Contains(body, "poll-sha-333") {
		t.Error("timeline missing poll SHA")
	}

	t.Logf("Successfully recorded %d deployment events using all three detection methods", len(events))
}
