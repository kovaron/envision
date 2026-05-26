// internal/db/users_test.go
package db

import (
	"testing"

	"go-github-tracker/internal/models"
)

func TestCreateUser(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	user := &models.User{
		Username:     "admin",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}

	err = database.CreateUser(user)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if user.ID == 0 {
		t.Error("expected user ID to be set")
	}
}

func TestGetUserByUsername(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	user := &models.User{Username: "admin", PasswordHash: "hash", Role: "admin"}
	database.CreateUser(user)

	found, err := database.GetUserByUsername("admin")
	if err != nil {
		t.Fatalf("GetUserByUsername failed: %v", err)
	}

	if found.Username != "admin" {
		t.Errorf("expected username 'admin', got '%s'", found.Username)
	}
}

func TestListUsers(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create multiple users
	database.CreateUser(&models.User{Username: "user1", PasswordHash: "hash", Role: "admin"})
	database.CreateUser(&models.User{Username: "user2", PasswordHash: "hash", Role: "viewer"})
	database.CreateUser(&models.User{Username: "user3", PasswordHash: "hash", Role: "editor"})

	users, err := database.ListUsers()
	if err != nil {
		t.Fatalf("ListUsers failed: %v", err)
	}

	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
}

func TestDeleteUser(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	user := &models.User{Username: "todelete", PasswordHash: "hash", Role: "viewer"}
	database.CreateUser(user)

	// Verify user exists
	users, _ := database.ListUsers()
	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}

	// Delete user
	err = database.DeleteUser(user.ID)
	if err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}

	// Verify user is gone
	users, _ = database.ListUsers()
	if len(users) != 0 {
		t.Errorf("expected 0 users after delete, got %d", len(users))
	}
}

func TestGetUserByEmail(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	email := "test@example.com"
	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hash",
		Email:        &email,
		Role:         "viewer",
	}
	database.CreateUser(user)

	found, err := database.GetUserByEmail(email)
	if err != nil {
		t.Fatalf("GetUserByEmail failed: %v", err)
	}

	if found == nil {
		t.Fatal("expected to find user by email")
	}

	if found.Username != "testuser" {
		t.Errorf("expected username 'testuser', got '%s'", found.Username)
	}
}

func TestGetUserByEmail_CaseInsensitive(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	email := "Test@Example.Com"
	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hash",
		Email:        &email,
		Role:         "viewer",
	}
	database.CreateUser(user)

	// Search with lowercase
	found, err := database.GetUserByEmail("test@example.com")
	if err != nil {
		t.Fatalf("GetUserByEmail failed: %v", err)
	}

	if found == nil {
		t.Fatal("expected to find user by email with different case")
	}
}
