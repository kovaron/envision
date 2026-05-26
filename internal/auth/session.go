package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

const SessionDuration = 24 * time.Hour

type SessionManager struct {
	db *db.DB
}

func NewSessionManager(database *db.DB) *SessionManager {
	return &SessionManager{db: database}
}

// CreateSession generates a new session for a user
func (sm *SessionManager) CreateSession(userID int64) (*models.Session, error) {
	token, err := generateSessionToken()
	if err != nil {
		return nil, err
	}

	session := &models.Session{
		ID:        token,
		UserID:    userID,
		ExpiresAt: time.Now().Add(SessionDuration),
	}

	if err := sm.db.CreateSession(session); err != nil {
		return nil, err
	}

	return session, nil
}

// ValidateSession checks if a session is valid and not expired
func (sm *SessionManager) ValidateSession(sessionID string) (*models.Session, error) {
	session, err := sm.db.GetSession(sessionID)
	if err != nil {
		// Check if it's a "not found" error
		if strings.Contains(err.Error(), "session not found") {
			return nil, nil
		}
		return nil, err
	}
	if session == nil {
		return nil, nil
	}
	if time.Now().After(session.ExpiresAt) {
		sm.db.DeleteSession(sessionID)
		return nil, nil
	}
	return session, nil
}

// DeleteSession removes a session (logout)
func (sm *SessionManager) DeleteSession(sessionID string) error {
	return sm.db.DeleteSession(sessionID)
}

// CleanupExpired removes all expired sessions
func (sm *SessionManager) CleanupExpired() (int64, error) {
	return sm.db.DeleteExpiredSessions()
}

func generateSessionToken() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return hex.EncodeToString(bytes), nil
}
