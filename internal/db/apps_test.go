package db

import (
	"testing"

	"go-github-tracker/internal/models"
)

func TestCreateApp(t *testing.T) {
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

	app := &models.App{
		RepositoryID: repo.ID,
		Name:         "frontend",
	}

	err = db.CreateApp(app)
	if err != nil {
		t.Fatalf("CreateApp failed: %v", err)
	}

	if app.ID == 0 {
		t.Error("expected app.ID to be set after creation")
	}
}

func TestListAppsByRepository(t *testing.T) {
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

	db.CreateApp(&models.App{RepositoryID: repo.ID, Name: "frontend"})
	db.CreateApp(&models.App{RepositoryID: repo.ID, Name: "backend"})
	db.CreateApp(&models.App{RepositoryID: repo.ID, Name: "worker"})

	apps, err := db.ListAppsByRepository(repo.ID)
	if err != nil {
		t.Fatalf("ListAppsByRepository failed: %v", err)
	}

	if len(apps) != 3 {
		t.Errorf("expected 3 apps, got %d", len(apps))
	}
}

func TestGetApp(t *testing.T) {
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

	fetched, err := db.GetApp(app.ID)
	if err != nil {
		t.Fatalf("GetApp failed: %v", err)
	}

	if fetched.Name != "frontend" {
		t.Errorf("expected Name 'frontend', got '%s'", fetched.Name)
	}
}

func TestDeleteApp(t *testing.T) {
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

	err = db.DeleteApp(app.ID)
	if err != nil {
		t.Fatalf("DeleteApp failed: %v", err)
	}

	apps, _ := db.ListAppsByRepository(repo.ID)
	if len(apps) != 0 {
		t.Errorf("expected 0 apps after delete, got %d", len(apps))
	}
}
