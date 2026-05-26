package db

import (
	"testing"

	"go-github-tracker/internal/models"
)

func TestCreateEnvironment(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository first
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	db.CreateRepository(repo)

	env := &models.Environment{
		RepositoryID: repo.ID,
		Name:         "Production",
		DisplayOrder: 1,
		AuthType:     "bearer",
		AuthUser:     "",
		AuthPass:     "secret-token-123",
	}

	err = db.CreateEnvironment(env)
	if err != nil {
		t.Fatalf("CreateEnvironment failed: %v", err)
	}

	if env.ID == 0 {
		t.Error("expected env.ID to be set after creation")
	}

	// Verify auth fields were saved
	retrieved, err := db.GetEnvironmentByName(repo.ID, "Production")
	if err != nil {
		t.Fatalf("GetEnvironmentByName failed: %v", err)
	}
	if retrieved.AuthType != "bearer" {
		t.Errorf("expected auth_type 'bearer', got '%s'", retrieved.AuthType)
	}
	if retrieved.AuthPass != "secret-token-123" {
		t.Errorf("expected auth_pass to be saved")
	}
}

func TestListEnvironmentsByRepository(t *testing.T) {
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

	db.CreateEnvironment(&models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 0, AuthType: "none"})
	db.CreateEnvironment(&models.Environment{RepositoryID: repo.ID, Name: "Staging", DisplayOrder: 1, AuthType: "basic", AuthUser: "admin", AuthPass: "pass123"})
	db.CreateEnvironment(&models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 2, AuthType: "bearer", AuthPass: "token-xyz"})

	envs, err := db.ListEnvironmentsByRepository(repo.ID)
	if err != nil {
		t.Fatalf("ListEnvironmentsByRepository failed: %v", err)
	}

	if len(envs) != 3 {
		t.Errorf("expected 3 environments, got %d", len(envs))
	}

	// Verify order
	if envs[0].Name != "Dev" || envs[1].Name != "Staging" || envs[2].Name != "Prod" {
		t.Error("environments not in expected order")
	}

	// Verify auth fields are returned
	if envs[1].AuthType != "basic" {
		t.Errorf("expected Staging auth_type 'basic', got '%s'", envs[1].AuthType)
	}
	if envs[1].AuthUser != "admin" {
		t.Errorf("expected Staging auth_user 'admin', got '%s'", envs[1].AuthUser)
	}
	if envs[2].AuthType != "bearer" {
		t.Errorf("expected Prod auth_type 'bearer', got '%s'", envs[2].AuthType)
	}
}

func TestDeleteEnvironment(t *testing.T) {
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

	env := &models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 0}
	db.CreateEnvironment(env)

	err = db.DeleteEnvironment(env.ID)
	if err != nil {
		t.Fatalf("DeleteEnvironment failed: %v", err)
	}

	envs, _ := db.ListEnvironmentsByRepository(repo.ID)
	if len(envs) != 0 {
		t.Errorf("expected 0 environments after delete, got %d", len(envs))
	}
}

func TestCascadeDeleteEnvironments(t *testing.T) {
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

	db.CreateEnvironment(&models.Environment{RepositoryID: repo.ID, Name: "Dev", DisplayOrder: 0})
	db.CreateEnvironment(&models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 1})

	// Delete repository should cascade to environments
	db.DeleteRepository(repo.ID)

	envs, _ := db.ListEnvironmentsByRepository(repo.ID)
	if len(envs) != 0 {
		t.Errorf("expected environments to be cascade deleted, got %d", len(envs))
	}
}

func TestUpdateEnvironmentAuth(t *testing.T) {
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

	env := &models.Environment{
		RepositoryID: repo.ID,
		Name:         "Staging",
		DisplayOrder: 0,
		AuthType:     "none",
	}
	db.CreateEnvironment(env)

	// Update to basic auth
	err = db.UpdateEnvironmentAuth(env.ID, "basic", "testuser", "testpass")
	if err != nil {
		t.Fatalf("UpdateEnvironmentAuth failed: %v", err)
	}

	// Verify update
	updated, err := db.GetEnvironmentByName(repo.ID, "Staging")
	if err != nil {
		t.Fatalf("GetEnvironmentByName failed: %v", err)
	}
	if updated.AuthType != "basic" {
		t.Errorf("expected auth_type 'basic', got '%s'", updated.AuthType)
	}
	if updated.AuthUser != "testuser" {
		t.Errorf("expected auth_user 'testuser', got '%s'", updated.AuthUser)
	}
	if updated.AuthPass != "testpass" {
		t.Errorf("expected auth_pass 'testpass', got '%s'", updated.AuthPass)
	}

	// Update to bearer auth
	err = db.UpdateEnvironmentAuth(env.ID, "bearer", "", "bearer-token-xyz")
	if err != nil {
		t.Fatalf("UpdateEnvironmentAuth failed: %v", err)
	}

	updated, _ = db.GetEnvironmentByName(repo.ID, "Staging")
	if updated.AuthType != "bearer" {
		t.Errorf("expected auth_type 'bearer', got '%s'", updated.AuthType)
	}
	if updated.AuthUser != "" {
		t.Errorf("expected auth_user to be empty for bearer, got '%s'", updated.AuthUser)
	}
	if updated.AuthPass != "bearer-token-xyz" {
		t.Errorf("expected auth_pass 'bearer-token-xyz', got '%s'", updated.AuthPass)
	}
}
