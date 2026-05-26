package auth

import (
	"testing"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func TestFindOrCreateUser_NewUser(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	sm := NewSessionManager(database)
	g := &GoogleAuthHandler{db: database, sessionManager: sm}

	// Test: new user should be auto-created as viewer
	user, err := g.findOrCreateUser(&GoogleUserInfo{
		Email:         "newuser@example.com",
		VerifiedEmail: true,
		Name:          "New User",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user == nil {
		t.Fatal("expected user to be created")
	}
	if user.Role != models.RoleViewer {
		t.Errorf("expected role viewer, got %s", user.Role)
	}
	if user.Username != "newuser@example.com" {
		t.Errorf("expected username 'newuser@example.com', got %s", user.Username)
	}
}

func TestFindOrCreateUser_ExistingUser(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create existing user with email
	email := "existing@example.com"
	existingUser := &models.User{
		Username:     email,
		PasswordHash: "",
		Email:        &email,
		Role:         models.RoleEditor,
	}
	if err := database.CreateUser(existingUser); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	sm := NewSessionManager(database)
	g := &GoogleAuthHandler{db: database, sessionManager: sm}

	// Test: existing user should be found
	user, err := g.findOrCreateUser(&GoogleUserInfo{
		Email:         "existing@example.com",
		VerifiedEmail: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if user == nil {
		t.Fatal("expected to find existing user")
	}
	if user.ID != existingUser.ID {
		t.Errorf("expected user ID %d, got %d", existingUser.ID, user.ID)
	}
	// Should retain original role
	if user.Role != models.RoleEditor {
		t.Errorf("expected role editor, got %s", user.Role)
	}
}

func TestFindOrCreateUser_CaseInsensitiveEmail(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	sm := NewSessionManager(database)
	g := &GoogleAuthHandler{db: database, sessionManager: sm}

	// Create user with lowercase email
	user1, err := g.findOrCreateUser(&GoogleUserInfo{
		Email:         "Test@Example.Com",
		VerifiedEmail: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Try to find with different case - should find existing user
	user2, err := g.findOrCreateUser(&GoogleUserInfo{
		Email:         "test@example.com",
		VerifiedEmail: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if user1.ID != user2.ID {
		t.Errorf("expected same user ID, got %d and %d", user1.ID, user2.ID)
	}
}
