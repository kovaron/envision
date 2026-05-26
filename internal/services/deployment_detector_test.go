package services

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func setupDetectorTestDB(t *testing.T) *db.DB {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return database
}

func TestDetectDeployment_NewSHA(t *testing.T) {
	database := setupDetectorTestDB(t)
	defer database.Close()

	// Setup test data
	repo := &models.Repository{RepoOwner: "test", RepoName: "repo"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 0}
	database.CreateEnvironment(env)

	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"sha": "newsha123"}`))
	}))
	defer server.Close()

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    server.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	detector := NewDeploymentDetector(database, NewVersionFetcher())

	result, err := detector.CheckAndRecord(appEnv.ID, "manual")
	if err != nil {
		t.Fatalf("CheckAndRecord failed: %v", err)
	}

	if !result.Changed {
		t.Error("expected Changed to be true for new deployment")
	}

	if result.CurrentSHA != "newsha123" {
		t.Errorf("expected CurrentSHA 'newsha123', got '%s'", result.CurrentSHA)
	}

	// Verify event was recorded
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Errorf("expected 1 event recorded, got %d", len(events))
	}
}

func TestDetectDeployment_SameSHA(t *testing.T) {
	database := setupDetectorTestDB(t)
	defer database.Close()

	repo := &models.Repository{RepoOwner: "test", RepoName: "repo"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 0}
	database.CreateEnvironment(env)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"sha": "samesha"}`))
	}))
	defer server.Close()

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    server.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	// Record initial deployment
	database.RecordDeploymentEvent(&models.DeploymentEvent{
		AppEnvironmentID: appEnv.ID,
		SHA:              "samesha",
		DetectionMethod:  "manual",
	})

	detector := NewDeploymentDetector(database, NewVersionFetcher())

	result, err := detector.CheckAndRecord(appEnv.ID, "poll")
	if err != nil {
		t.Fatalf("CheckAndRecord failed: %v", err)
	}

	if result.Changed {
		t.Error("expected Changed to be false for same SHA")
	}

	// Verify no new event was recorded
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Errorf("expected still 1 event (no new), got %d", len(events))
	}
}

func TestDetectDeployment_FetchError(t *testing.T) {
	database := setupDetectorTestDB(t)
	defer database.Close()

	repo := &models.Repository{RepoOwner: "test", RepoName: "repo"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 0}
	database.CreateEnvironment(env)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    server.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	detector := NewDeploymentDetector(database, NewVersionFetcher())

	result, err := detector.CheckAndRecord(appEnv.ID, "manual")

	// Should return result with error, not fail completely
	if err != nil {
		t.Fatalf("CheckAndRecord should not return error, got: %v", err)
	}

	if result.Error == "" {
		t.Error("expected Error to be set for fetch failure")
	}
}
