// internal/db/sessions_test.go
package db

import (
	"testing"
	"time"

	"go-github-tracker/internal/models"
)

func TestCreateSession(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user first
	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}
	database.CreateUser(user)

	// Create session
	session := &models.Session{
		ID:        "session-123",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}

	err = database.CreateSession(session)
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Verify session was created
	retrieved, err := database.GetSession(session.ID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}

	if retrieved.ID != session.ID {
		t.Errorf("expected session ID '%s', got '%s'", session.ID, retrieved.ID)
	}
	if retrieved.UserID != user.ID {
		t.Errorf("expected user ID %d, got %d", user.ID, retrieved.UserID)
	}
}

func TestGetSession(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user first
	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}
	database.CreateUser(user)

	t.Run("valid session", func(t *testing.T) {
		session := &models.Session{
			ID:        "valid-session",
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(24 * time.Hour),
		}
		database.CreateSession(session)

		retrieved, err := database.GetSession("valid-session")
		if err != nil {
			t.Fatalf("GetSession failed: %v", err)
		}

		if retrieved.ID != "valid-session" {
			t.Errorf("expected session ID 'valid-session', got '%s'", retrieved.ID)
		}
	})

	t.Run("expired session", func(t *testing.T) {
		expiredSession := &models.Session{
			ID:        "expired-session",
			UserID:    user.ID,
			ExpiresAt: time.Now().Add(-1 * time.Hour), // Already expired
		}
		database.CreateSession(expiredSession)

		// Should still be able to retrieve it
		retrieved, err := database.GetSession("expired-session")
		if err != nil {
			t.Fatalf("GetSession failed: %v", err)
		}

		// But check that it's actually expired
		if time.Now().Before(retrieved.ExpiresAt) {
			t.Error("expected session to be expired")
		}
	})

	t.Run("non-existent session", func(t *testing.T) {
		_, err := database.GetSession("non-existent")
		if err == nil {
			t.Error("expected error for non-existent session")
		}
	})
}

func TestDeleteExpiredSessions(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user first
	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}
	database.CreateUser(user)

	// Create some valid sessions
	validSession1 := &models.Session{
		ID:        "valid-1",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	database.CreateSession(validSession1)

	validSession2 := &models.Session{
		ID:        "valid-2",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(48 * time.Hour),
	}
	database.CreateSession(validSession2)

	// Create some expired sessions
	expiredSession1 := &models.Session{
		ID:        "expired-1",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	database.CreateSession(expiredSession1)

	expiredSession2 := &models.Session{
		ID:        "expired-2",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-2 * time.Hour),
	}
	database.CreateSession(expiredSession2)

	// Delete expired sessions
	count, err := database.DeleteExpiredSessions()
	if err != nil {
		t.Fatalf("DeleteExpiredSessions failed: %v", err)
	}

	if count != 2 {
		t.Errorf("expected 2 deleted sessions, got %d", count)
	}

	// Verify expired sessions are gone
	_, err = database.GetSession("expired-1")
	if err == nil {
		t.Error("expected expired-1 to be deleted")
	}

	_, err = database.GetSession("expired-2")
	if err == nil {
		t.Error("expected expired-2 to be deleted")
	}

	// Verify valid sessions still exist
	_, err = database.GetSession("valid-1")
	if err != nil {
		t.Errorf("valid-1 should still exist: %v", err)
	}

	_, err = database.GetSession("valid-2")
	if err != nil {
		t.Errorf("valid-2 should still exist: %v", err)
	}
}

func TestDeleteSession(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create user first
	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}
	database.CreateUser(user)

	// Create session
	session := &models.Session{
		ID:        "session-to-delete",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	database.CreateSession(session)

	// Delete session
	err = database.DeleteSession(session.ID)
	if err != nil {
		t.Fatalf("DeleteSession failed: %v", err)
	}

	// Verify session is gone
	_, err = database.GetSession(session.ID)
	if err == nil {
		t.Error("expected session to be deleted")
	}
}

func TestDeleteUserSessions(t *testing.T) {
	database, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	// Create users
	user1 := &models.User{
		Username:     "user1",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}
	database.CreateUser(user1)

	user2 := &models.User{
		Username:     "user2",
		PasswordHash: "hashed_password",
		Role:         "admin",
	}
	database.CreateUser(user2)

	// Create sessions for user1
	session1 := &models.Session{
		ID:        "user1-session1",
		UserID:    user1.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	database.CreateSession(session1)

	session2 := &models.Session{
		ID:        "user1-session2",
		UserID:    user1.ID,
		ExpiresAt: time.Now().Add(48 * time.Hour),
	}
	database.CreateSession(session2)

	// Create session for user2
	session3 := &models.Session{
		ID:        "user2-session1",
		UserID:    user2.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
	database.CreateSession(session3)

	// Delete all sessions for user1
	err = database.DeleteUserSessions(user1.ID)
	if err != nil {
		t.Fatalf("DeleteUserSessions failed: %v", err)
	}

	// Verify user1's sessions are gone
	_, err = database.GetSession("user1-session1")
	if err == nil {
		t.Error("expected user1-session1 to be deleted")
	}

	_, err = database.GetSession("user1-session2")
	if err == nil {
		t.Error("expected user1-session2 to be deleted")
	}

	// Verify user2's session still exists
	_, err = database.GetSession("user2-session1")
	if err != nil {
		t.Errorf("user2-session1 should still exist: %v", err)
	}
}
