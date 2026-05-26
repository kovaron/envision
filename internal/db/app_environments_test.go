package db

import (
	"testing"

	"go-github-tracker/internal/models"
)

func setupAppEnvTestData(t *testing.T, db *DB) (*models.Repository, *models.App, *models.Environment) {
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repo: %v", err)
	}

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	if err := db.CreateApp(app); err != nil {
		t.Fatalf("failed to create app: %v", err)
	}

	env := &models.Environment{RepositoryID: repo.ID, Name: "Production", DisplayOrder: 0}
	if err := db.CreateEnvironment(env); err != nil {
		t.Fatalf("failed to create env: %v", err)
	}

	return repo, app, env
}

func TestCreateAppEnvironment(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	_, app, env := setupAppEnvTestData(t, db)

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    "https://prod.example.com/version",
		JSONPath:      "$.git.sha",
	}

	err = db.CreateAppEnvironment(appEnv)
	if err != nil {
		t.Fatalf("CreateAppEnvironment failed: %v", err)
	}

	if appEnv.ID == 0 {
		t.Error("expected appEnv.ID to be set after creation")
	}
}

func TestListAppEnvironmentsByApp(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo, app, _ := setupAppEnvTestData(t, db)

	// Create more environments
	envStaging := &models.Environment{RepositoryID: repo.ID, Name: "Staging", DisplayOrder: 1}
	db.CreateEnvironment(envStaging)
	envDev := &models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 2}
	db.CreateEnvironment(envDev)

	// Get all environments for this repo
	envs, _ := db.ListEnvironmentsByRepository(repo.ID)

	// Create app environments for each
	for _, env := range envs {
		db.CreateAppEnvironment(&models.AppEnvironment{
			AppID:         app.ID,
			EnvironmentID: env.ID,
			VersionURL:    "https://" + env.Name + ".example.com/version",
			JSONPath:      "$.sha",
		})
	}

	appEnvs, err := db.ListAppEnvironmentsByApp(app.ID)
	if err != nil {
		t.Fatalf("ListAppEnvironmentsByApp failed: %v", err)
	}

	if len(appEnvs) != 3 {
		t.Errorf("expected 3 app environments, got %d", len(appEnvs))
	}
}

func TestUpdateAppEnvironment(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	_, app, env := setupAppEnvTestData(t, db)

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    "https://old.example.com/version",
		JSONPath:      "$.sha",
	}
	db.CreateAppEnvironment(appEnv)

	// Update
	appEnv.VersionURL = "https://new.example.com/version"
	appEnv.JSONPath = "$.git.commit"
	err = db.UpdateAppEnvironment(appEnv)
	if err != nil {
		t.Fatalf("UpdateAppEnvironment failed: %v", err)
	}

	// Verify
	appEnvs, _ := db.ListAppEnvironmentsByApp(app.ID)
	if appEnvs[0].VersionURL != "https://new.example.com/version" {
		t.Errorf("expected updated URL, got '%s'", appEnvs[0].VersionURL)
	}
}

func TestCascadeDeleteAppEnvironments(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	_, app, env := setupAppEnvTestData(t, db)

	db.CreateAppEnvironment(&models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    "https://prod.example.com/version",
		JSONPath:      "$.sha",
	})

	// Delete app should cascade
	db.DeleteApp(app.ID)

	appEnvs, _ := db.ListAppEnvironmentsByApp(app.ID)
	if len(appEnvs) != 0 {
		t.Errorf("expected app environments to be cascade deleted, got %d", len(appEnvs))
	}
}
