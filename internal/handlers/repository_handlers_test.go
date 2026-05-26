package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func setupTestHandler(t *testing.T) (*Handler, *db.DB) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	handler := NewHandler(database, "/Users/kovaron/projects/git-env-visualizer/untitled/templates")
	return handler, database
}

func TestListRepositories_Empty(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.HandleIndex(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// Should contain "No repositories" or similar
	body := w.Body.String()
	if !strings.Contains(strings.ToLower(body), "repositor") {
		t.Errorf("expected response to mention repositories, got: %s", body)
	}
}

func TestListRepositories_WithData(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Add test data
	database.CreateRepository(&models.Repository{RepoOwner: "golang", RepoName: "go"})
	database.CreateRepository(&models.Repository{RepoOwner: "docker", RepoName: "cli"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	handler.HandleIndex(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "golang/go") {
		t.Error("expected response to contain 'golang/go'")
	}
	if !strings.Contains(body, "docker/cli") {
		t.Error("expected response to contain 'docker/cli'")
	}
}

func TestCreateRepository(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	form := url.Values{}
	form.Add("repo_owner", "kubernetes")
	form.Add("repo_name", "kubernetes")

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	handler.HandleIndex(w, req)

	// Should redirect after successful creation
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 redirect, got %d", w.Code)
	}

	// Verify repository was created
	repos, _ := database.ListRepositories()
	if len(repos) != 1 {
		t.Errorf("expected 1 repository, got %d", len(repos))
	}
	if repos[0].RepoOwner != "kubernetes" {
		t.Errorf("expected owner 'kubernetes', got '%s'", repos[0].RepoOwner)
	}
}

func TestRepositoryView_NotFound(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Request non-existent repository
	req := httptest.NewRequest(http.MethodGet, "/repo/999", nil)
	w := httptest.NewRecorder()

	handler.HandleRepositoryView(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

func TestRepositoryView_Empty(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository with no apps/environments
	repo := &models.Repository{RepoOwner: "test", RepoName: "empty-repo"}
	database.CreateRepository(repo)

	req := httptest.NewRequest(http.MethodGet, "/repo/"+string(rune(repo.ID+'0')), nil)
	w := httptest.NewRecorder()

	handler.HandleRepositoryView(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test/empty-repo") {
		t.Error("expected response to contain repository name")
	}
	if !strings.Contains(body, "No applications configured") && !strings.Contains(body, "No environments configured") {
		t.Error("expected response to indicate empty state")
	}
}

func TestRepositoryView_WithData(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "full-repo"}
	database.CreateRepository(repo)

	// Create environments
	env1 := &models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 1}
	env2 := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 2}
	database.CreateEnvironment(env1)
	database.CreateEnvironment(env2)

	// Create apps
	app1 := &models.App{RepositoryID: repo.ID, Name: "api"}
	app2 := &models.App{RepositoryID: repo.ID, Name: "web"}
	database.CreateApp(app1)
	database.CreateApp(app2)

	// Create app environments
	appEnv1 := &models.AppEnvironment{
		AppID:         app1.ID,
		EnvironmentID: env1.ID,
		VersionURL:    "http://api.dev/version",
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv1)

	// Record a deployment event
	event := &models.DeploymentEvent{
		AppEnvironmentID: appEnv1.ID,
		SHA:              "abc123def456",
		DetectionMethod:  "poll",
	}
	database.RecordDeploymentEvent(event)

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/repo/"+string(rune(repo.ID+'0')), nil)
	w := httptest.NewRecorder()

	handler.HandleRepositoryView(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test/full-repo") {
		t.Error("expected response to contain repository name")
	}
	if !strings.Contains(body, "api") {
		t.Error("expected response to contain app 'api'")
	}
	if !strings.Contains(body, "web") {
		t.Error("expected response to contain app 'web'")
	}
	if !strings.Contains(body, "Dev") {
		t.Error("expected response to contain environment 'Dev'")
	}
	if !strings.Contains(body, "Prod") {
		t.Error("expected response to contain environment 'Prod'")
	}
	if !strings.Contains(body, "abc123def456") {
		t.Error("expected response to contain deployed SHA")
	}
	if !strings.Contains(body, "Deployment Matrix") {
		t.Error("expected response to contain 'Deployment Matrix'")
	}
	if !strings.Contains(body, "Fetching Timeline") {
		t.Error("expected response to contain 'Fetching Timeline'")
	}
}

func TestRepositorySettings_GET(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "settings-test"}
	database.CreateRepository(repo)

	// Create environments
	env1 := &models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 1}
	env2 := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 2}
	database.CreateEnvironment(env1)
	database.CreateEnvironment(env2)

	// Create apps with app environments
	app1 := &models.App{RepositoryID: repo.ID, Name: "api"}
	database.CreateApp(app1)

	appEnv1 := &models.AppEnvironment{
		AppID:         app1.ID,
		EnvironmentID: env1.ID,
		VersionURL:    "http://api.dev/version",
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv1)

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/repo/"+string(rune(repo.ID+'0'))+"/settings", nil)
	w := httptest.NewRecorder()

	handler.HandleRepositorySettings(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test/settings-test") {
		t.Error("expected response to contain repository name")
	}
	if !strings.Contains(body, "Dev") {
		t.Error("expected response to contain environment 'Dev'")
	}
	if !strings.Contains(body, "Prod") {
		t.Error("expected response to contain environment 'Prod'")
	}
	if !strings.Contains(body, "api") {
		t.Error("expected response to contain app 'api'")
	}
	if !strings.Contains(body, "http://api.dev/version") {
		t.Error("expected response to contain version URL")
	}
}

func TestRepositorySettings_POST_AddEnvironment(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "add-env-test"}
	database.CreateRepository(repo)

	// Add environment via POST
	form := url.Values{}
	form.Add("action", "add_environment")
	form.Add("env_name", "Staging")
	form.Add("env_order", "10")

	req := httptest.NewRequest(http.MethodPost, "/repo/"+string(rune(repo.ID+'0'))+"/settings", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	handler.HandleRepositorySettings(w, req)

	// Should redirect after successful creation
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 redirect, got %d", w.Code)
	}

	// Verify environment was created
	envs, _ := database.ListEnvironmentsByRepository(repo.ID)
	if len(envs) != 1 {
		t.Errorf("expected 1 environment, got %d", len(envs))
	}
	if envs[0].Name != "Staging" {
		t.Errorf("expected name 'Staging', got '%s'", envs[0].Name)
	}
	if envs[0].DisplayOrder != 10 {
		t.Errorf("expected display_order 10, got %d", envs[0].DisplayOrder)
	}
}

func TestRepositorySettings_POST_AddApp(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "add-app-test"}
	database.CreateRepository(repo)

	// Create environments
	env1 := &models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 1}
	env2 := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 2}
	database.CreateEnvironment(env1)
	database.CreateEnvironment(env2)

	// Add app with environment URLs via POST
	form := url.Values{}
	form.Add("action", "add_app")
	form.Add("app_name", "web-service")
	form.Add("url_"+string(rune(env1.ID+'0')), "http://web.dev/version")
	form.Add("jsonpath_"+string(rune(env1.ID+'0')), "$.commit")
	form.Add("url_"+string(rune(env2.ID+'0')), "http://web.prod/version")
	form.Add("jsonpath_"+string(rune(env2.ID+'0')), "$.commit")

	req := httptest.NewRequest(http.MethodPost, "/repo/"+string(rune(repo.ID+'0'))+"/settings", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	handler.HandleRepositorySettings(w, req)

	// Should redirect after successful creation
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 redirect, got %d", w.Code)
	}

	// Verify app was created
	apps, _ := database.ListAppsByRepository(repo.ID)
	if len(apps) != 1 {
		t.Errorf("expected 1 app, got %d", len(apps))
	}
	if apps[0].Name != "web-service" {
		t.Errorf("expected name 'web-service', got '%s'", apps[0].Name)
	}

	// Verify app environments were created
	appEnvs, _ := database.ListAppEnvironmentsByApp(apps[0].ID)
	if len(appEnvs) != 2 {
		t.Errorf("expected 2 app environments, got %d", len(appEnvs))
	}

	// Check first app environment (Dev)
	if appEnvs[0].EnvironmentID != env1.ID {
		t.Errorf("expected environment_id %d, got %d", env1.ID, appEnvs[0].EnvironmentID)
	}
	if appEnvs[0].VersionURL != "http://web.dev/version" {
		t.Errorf("expected version_url 'http://web.dev/version', got '%s'", appEnvs[0].VersionURL)
	}
	if appEnvs[0].JSONPath != "$.commit" {
		t.Errorf("expected json_path '$.commit', got '%s'", appEnvs[0].JSONPath)
	}

	// Check second app environment (Prod)
	if appEnvs[1].EnvironmentID != env2.ID {
		t.Errorf("expected environment_id %d, got %d", env2.ID, appEnvs[1].EnvironmentID)
	}
	if appEnvs[1].VersionURL != "http://web.prod/version" {
		t.Errorf("expected version_url 'http://web.prod/version', got '%s'", appEnvs[1].VersionURL)
	}
	if appEnvs[1].JSONPath != "$.commit" {
		t.Errorf("expected json_path '$.commit', got '%s'", appEnvs[1].JSONPath)
	}
}

func TestDeleteRepository(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create a test repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "delete-test"}
	database.CreateRepository(repo)

	// Verify repository exists
	repos, _ := database.ListRepositories()
	if len(repos) != 1 {
		t.Fatalf("expected 1 repository before delete, got %d", len(repos))
	}

	// Send POST request to delete the repository
	req := httptest.NewRequest(http.MethodPost, "/repo/"+string(rune(repo.ID+'0'))+"/delete", nil)
	w := httptest.NewRecorder()

	handler.HandleDeleteRepository(w, req)

	// Should redirect to home page
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 redirect, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if location != "/" {
		t.Errorf("expected redirect to '/', got '%s'", location)
	}

	// Verify repository was deleted
	repos, _ = database.ListRepositories()
	if len(repos) != 0 {
		t.Errorf("expected 0 repositories after delete, got %d", len(repos))
	}
}

func TestDeleteApp(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create a test repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "app-delete-test"}
	database.CreateRepository(repo)

	// Create a test app
	app := &models.App{RepositoryID: repo.ID, Name: "test-app"}
	database.CreateApp(app)

	// Verify app exists
	apps, _ := database.ListAppsByRepository(repo.ID)
	if len(apps) != 1 {
		t.Fatalf("expected 1 app before delete, got %d", len(apps))
	}

	// Send POST request to delete the app
	req := httptest.NewRequest(http.MethodPost, "/repo/"+string(rune(repo.ID+'0'))+"/app/"+string(rune(app.ID+'0'))+"/delete", nil)
	w := httptest.NewRecorder()

	handler.HandleDeleteApp(w, req)

	// Should redirect to settings page
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 redirect, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	expectedLocation := "/repo/" + string(rune(repo.ID+'0')) + "/settings"
	if location != expectedLocation {
		t.Errorf("expected redirect to '%s', got '%s'", expectedLocation, location)
	}

	// Verify app was deleted
	apps, _ = database.ListAppsByRepository(repo.ID)
	if len(apps) != 0 {
		t.Errorf("expected 0 apps after delete, got %d", len(apps))
	}
}

func TestManualRefresh(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "refresh-test"}
	database.CreateRepository(repo)

	// Create environment
	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 1}
	database.CreateEnvironment(env)

	// Create app
	app := &models.App{RepositoryID: repo.ID, Name: "api"}
	database.CreateApp(app)

	// Create mock server that returns a version
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"version": "abc123"}`))
	}))
	defer server.Close()

	// Create app environment with mock server URL
	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    server.URL,
		JSONPath:      "$.version",
	}
	database.CreateAppEnvironment(appEnv)

	// Verify no deployment events exist initially
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 0 {
		t.Fatalf("expected 0 events before refresh, got %d", len(events))
	}

	// Send POST request to trigger refresh
	req := httptest.NewRequest(http.MethodPost, "/repo/"+string(rune(repo.ID+'0'))+"/refresh", nil)
	w := httptest.NewRecorder()

	handler.HandleRefresh(w, req)

	// Should redirect back to repository view
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 redirect, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	expectedLocation := "/repo/" + string(rune(repo.ID+'0'))
	if location != expectedLocation {
		t.Errorf("expected redirect to '%s', got '%s'", expectedLocation, location)
	}

	// Verify deployment event was recorded
	events, _ = database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Errorf("expected 1 event after refresh, got %d", len(events))
	}

	if len(events) > 0 {
		if events[0].SHA != "abc123" {
			t.Errorf("expected SHA 'abc123', got '%s'", events[0].SHA)
		}
		if events[0].DetectionMethod != "manual" {
			t.Errorf("expected detection_method 'manual', got '%s'", events[0].DetectionMethod)
		}
	}
}

// TestCommits shows the commits browser with commits, tags, and issues
func TestCommits(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository
	repo := &models.Repository{RepoOwner: "test", RepoName: "commits-test"}
	database.CreateRepository(repo)

	// Create commits
	commit1 := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "abc123def456",
		Message:    "Fix bug ABC-123",
		AuthorName: "John Doe",
		AuthorDate: time.Now().Add(-2 * time.Hour),
		HTMLURL:    "https://github.com/test/commits-test/commit/abc123def456",
	}
	commit2 := &models.Commit{
		RepoID:     repo.ID,
		SHA:        "def456ghi789",
		Message:    "Add feature XYZ-456",
		AuthorName: "Jane Smith",
		AuthorDate: time.Now().Add(-1 * time.Hour),
		HTMLURL:    "https://github.com/test/commits-test/commit/def456ghi789",
	}
	database.CreateCommit(commit1)
	database.CreateCommit(commit2)

	// Create tag pointing to commit1
	tag := &models.Tag{
		RepoID:     repo.ID,
		Name:       "v1.0.0",
		SHA:        "abc123def456",
		TagType:    "annotated",
		TaggerName: "John Doe",
		HTMLURL:    "https://github.com/test/commits-test/releases/tag/v1.0.0",
	}
	database.CreateTag(tag)

	// Create issue pattern
	pattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://jira.example.com/browse/",
	}
	database.CreateIssuePattern(pattern)

	// Create commit issues
	issue1 := &models.CommitIssue{
		CommitID: commit1.ID,
		IssueKey: "ABC-123",
		IssueURL: "https://jira.example.com/browse/ABC-123",
	}
	issue2 := &models.CommitIssue{
		CommitID: commit2.ID,
		IssueKey: "XYZ-456",
		IssueURL: "https://jira.example.com/browse/XYZ-456",
	}
	database.CreateCommitIssue(issue1)
	database.CreateCommitIssue(issue2)

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/repo/"+string(rune(repo.ID+'0'))+"/commits", nil)
	w := httptest.NewRecorder()

	handler.Commits(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test/commits-test") {
		t.Errorf("expected response to contain repository name, got: %s", body)
	}
	if !strings.Contains(body, "abc123d") {
		t.Errorf("expected response to contain commit SHA, got: %s", body)
	}
	if !strings.Contains(body, "Fix bug ABC-123") {
		t.Errorf("expected response to contain commit message, got: %s", body)
	}
	if !strings.Contains(body, "John Doe") {
		t.Errorf("expected response to contain author name, got: %s", body)
	}
	if !strings.Contains(body, "v1.0.0") {
		t.Errorf("expected response to contain tag name, got: %s", body)
	}
	if !strings.Contains(body, "ABC-123") {
		t.Errorf("expected response to contain issue key, got: %s", body)
	}
}

// TestCommits_Empty tests the commits browser with no commits
func TestCommits_Empty(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repository with no commits
	repo := &models.Repository{RepoOwner: "test", RepoName: "empty-commits"}
	database.CreateRepository(repo)

	// Make request
	req := httptest.NewRequest(http.MethodGet, "/repo/"+string(rune(repo.ID+'0'))+"/commits", nil)
	w := httptest.NewRecorder()

	handler.Commits(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "test/empty-commits") {
		t.Error("expected response to contain repository name")
	}
	if !strings.Contains(body, "No commits found") {
		t.Error("expected response to indicate no commits")
	}
}

// TestCommits_NotFound tests the commits browser with invalid repo ID
func TestCommits_NotFound(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Request non-existent repository
	req := httptest.NewRequest(http.MethodGet, "/repo/999/commits", nil)
	w := httptest.NewRecorder()

	handler.Commits(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", w.Code)
	}
}

// TestAddPattern tests adding an issue pattern via the settings form
func TestAddPattern(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repo
	repo := &models.Repository{RepoOwner: "test", RepoName: "repo", Provider: "github"}
	database.CreateRepository(repo)

	// Add pattern via form
	form := url.Values{}
	form.Set("action", "add_pattern")
	form.Set("pattern_name", "JIRA")
	form.Set("regex_pattern", `([A-Z]+-\d+)`)
	form.Set("base_url", "https://jira.example.com/browse/")

	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d/settings", repo.ID), strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	handler.HandleRepositorySettings(w, req)

	// Verify redirect
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected redirect, got %d", w.Code)
	}

	// Verify pattern was created
	patterns, _ := database.ListIssuePatterns(repo.ID)
	if len(patterns) != 1 {
		t.Fatalf("expected 1 pattern, got %d", len(patterns))
	}
	if patterns[0].Name != "JIRA" {
		t.Errorf("expected JIRA, got %s", patterns[0].Name)
	}
}

// TestDeletePattern tests deleting an issue pattern
func TestDeletePattern(t *testing.T) {
	handler, database := setupTestHandler(t)
	defer database.Close()

	// Create repo
	repo := &models.Repository{RepoOwner: "test", RepoName: "repo", Provider: "github"}
	database.CreateRepository(repo)

	// Create pattern
	pattern := &models.IssuePattern{
		RepoID:       repo.ID,
		Name:         "JIRA",
		RegexPattern: `([A-Z]+-\d+)`,
		BaseURL:      "https://jira.example.com/browse/",
	}
	database.CreateIssuePattern(pattern)

	// Verify pattern exists
	patterns, _ := database.ListIssuePatterns(repo.ID)
	if len(patterns) != 1 {
		t.Fatalf("expected 1 pattern before delete, got %d", len(patterns))
	}

	// Send DELETE request
	req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/repo/%d/patterns/%d/delete", repo.ID, pattern.ID), nil)
	w := httptest.NewRecorder()

	handler.HandleDeletePattern(w, req)

	// Verify redirect
	if w.Code != http.StatusSeeOther {
		t.Errorf("expected redirect, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	expectedLocation := fmt.Sprintf("/repo/%d/settings", repo.ID)
	if location != expectedLocation {
		t.Errorf("expected redirect to '%s', got '%s'", expectedLocation, location)
	}

	// Verify pattern was deleted
	patterns, _ = database.ListIssuePatterns(repo.ID)
	if len(patterns) != 0 {
		t.Errorf("expected 0 patterns after delete, got %d", len(patterns))
	}
}
