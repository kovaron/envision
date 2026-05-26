// internal/auth/session_test.go
package auth

import (
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func TestGenerateSessionToken(t *testing.T) {
	id1, err := generateSessionToken()
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	id2, err := generateSessionToken()
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	if id1 == id2 {
		t.Error("session IDs should be unique")
	}

	if len(id1) < 32 {
		t.Error("session ID should be at least 32 chars")
	}
}

func TestSessionManagerCreate(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user
	user := &models.User{Username: "admin", PasswordHash: "hash", Role: "admin"}
	database.CreateUser(user)

	sm := NewSessionManager(database)

	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	if session.ID == "" {
		t.Error("expected session ID to be set")
	}

	if session.UserID != user.ID {
		t.Errorf("expected user ID %d, got %d", user.ID, session.UserID)
	}

	if session.ExpiresAt.Before(time.Now()) {
		t.Error("expected session to expire in the future")
	}
}

func TestSessionManagerValidate(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user
	user := &models.User{Username: "admin", PasswordHash: "hash", Role: "admin"}
	database.CreateUser(user)

	sm := NewSessionManager(database)

	// Create session
	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Validate session
	found, err := sm.ValidateSession(session.ID)
	if err != nil {
		t.Fatalf("failed to validate session: %v", err)
	}

	if found == nil {
		t.Fatal("session should be found")
	}

	if found.UserID != user.ID {
		t.Errorf("expected user ID %d, got %d", user.ID, found.UserID)
	}
}

func TestSessionManagerDelete(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user
	user := &models.User{Username: "admin", PasswordHash: "hash", Role: "admin"}
	database.CreateUser(user)

	sm := NewSessionManager(database)

	// Create session
	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Delete session
	err = sm.DeleteSession(session.ID)
	if err != nil {
		t.Fatalf("failed to delete session: %v", err)
	}

	// Verify it's gone
	found, err := sm.ValidateSession(session.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found != nil {
		t.Error("session should be deleted")
	}
}

func TestSessionExpiry(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user
	user := &models.User{Username: "admin", PasswordHash: "hash", Role: "admin"}
	database.CreateUser(user)

	sm := NewSessionManager(database)

	// Create expired session manually
	expiredSession := &models.Session{
		ID:        "expired-session-id",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-1 * time.Hour), // Already expired
	}
	database.CreateSession(expiredSession)

	// Validate should return nil for expired session
	found, err := sm.ValidateSession(expiredSession.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found != nil {
		t.Error("expired session should not be returned")
	}
}

func TestCleanupExpiredSessions(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user
	user := &models.User{Username: "admin", PasswordHash: "hash", Role: "admin"}
	database.CreateUser(user)

	sm := NewSessionManager(database)

	// Create valid session
	validSession, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create valid session: %v", err)
	}

	// Create expired session
	expiredSession := &models.Session{
		ID:        "expired-session-id",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	database.CreateSession(expiredSession)

	// Cleanup expired sessions
	count, err := sm.CleanupExpired()
	if err != nil {
		t.Fatalf("failed to cleanup: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 expired session deleted, got %d", count)
	}

	// Valid session should still exist
	found, err := sm.ValidateSession(validSession.ID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found == nil {
		t.Error("valid session should still exist")
	}
}
