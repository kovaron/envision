package db

import (
	"fmt"
	"testing"
	"time"

	"go-github-tracker/internal/models"
)

func setupDeploymentTestData(t *testing.T, db *DB) *models.AppEnvironment {
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	db.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	db.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Production", DisplayOrder: 0}
	db.CreateEnvironment(env)

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    "https://prod.example.com/version",
		JSONPath:      "$.sha",
	}
	db.CreateAppEnvironment(appEnv)

	return appEnv
}

func TestRecordDeploymentEvent(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	appEnv := setupDeploymentTestData(t, db)

	event := &models.DeploymentEvent{
		AppEnvironmentID: appEnv.ID,
		SHA:              "abc123def456",
		DetectionMethod:  "manual",
	}

	err = db.RecordDeploymentEvent(event)
	if err != nil {
		t.Fatalf("RecordDeploymentEvent failed: %v", err)
	}

	if event.ID == 0 {
		t.Error("expected event.ID to be set after creation")
	}
}

func TestGetLatestDeploymentEvent(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	appEnv := setupDeploymentTestData(t, db)

	// Record multiple events
	db.RecordDeploymentEvent(&models.DeploymentEvent{
		AppEnvironmentID: appEnv.ID,
		SHA:              "old-sha",
		DetectionMethod:  "poll",
	})

	time.Sleep(1100 * time.Millisecond) // Ensure different timestamps (SQLite CURRENT_TIMESTAMP has second precision)

	db.RecordDeploymentEvent(&models.DeploymentEvent{
		AppEnvironmentID: appEnv.ID,
		SHA:              "new-sha",
		DetectionMethod:  "webhook",
	})

	latest, err := db.GetLatestDeploymentEvent(appEnv.ID)
	if err != nil {
		t.Fatalf("GetLatestDeploymentEvent failed: %v", err)
	}

	if latest.SHA != "new-sha" {
		t.Errorf("expected latest SHA 'new-sha', got '%s'", latest.SHA)
	}
}

func TestListDeploymentEventsByRepository(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	db.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	db.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Production", DisplayOrder: 0}
	db.CreateEnvironment(env)

	appEnv := &models.AppEnvironment{AppID: app.ID, EnvironmentID: env.ID, VersionURL: "https://example.com", JSONPath: "$.sha"}
	db.CreateAppEnvironment(appEnv)

	// Record events
	db.RecordDeploymentEvent(&models.DeploymentEvent{AppEnvironmentID: appEnv.ID, SHA: "sha1", DetectionMethod: "poll"})
	time.Sleep(1100 * time.Millisecond)
	db.RecordDeploymentEvent(&models.DeploymentEvent{AppEnvironmentID: appEnv.ID, SHA: "sha2", DetectionMethod: "manual"})
	time.Sleep(1100 * time.Millisecond)
	db.RecordDeploymentEvent(&models.DeploymentEvent{AppEnvironmentID: appEnv.ID, SHA: "sha3", DetectionMethod: "webhook"})

	events, err := db.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("ListDeploymentEventsByRepository failed: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("expected 3 events, got %d", len(events))
	}

	// Should be in reverse chronological order
	if events[0].SHA != "sha3" {
		t.Errorf("expected most recent event first, got '%s'", events[0].SHA)
	}
}

func TestListDeploymentEventsPagination(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	appEnv := setupDeploymentTestData(t, db)

	// Get repo ID from appEnv chain
	app, _ := db.GetApp(appEnv.AppID)

	// Record 5 events
	for i := 1; i <= 5; i++ {
		db.RecordDeploymentEvent(&models.DeploymentEvent{
			AppEnvironmentID: appEnv.ID,
			SHA:              fmt.Sprintf("sha%d", i),
			DetectionMethod:  "poll",
		})
		time.Sleep(1100 * time.Millisecond)
	}

	// Get first page (limit 2)
	events, _ := db.ListDeploymentEventsByRepository(app.RepositoryID, 2, 0)
	if len(events) != 2 {
		t.Errorf("expected 2 events on first page, got %d", len(events))
	}

	// Get second page
	events, _ = db.ListDeploymentEventsByRepository(app.RepositoryID, 2, 2)
	if len(events) != 2 {
		t.Errorf("expected 2 events on second page, got %d", len(events))
	}
}
