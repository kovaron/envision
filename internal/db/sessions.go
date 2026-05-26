// internal/db/sessions.go
package db

import (
	"database/sql"
	"fmt"
	"time"

	"go-github-tracker/internal/models"
)

// CreateSession creates a new session
func (d *DB) CreateSession(session *models.Session) error {
	_, err := d.Exec(
		`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`,
		session.ID, session.UserID, session.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert session: %w", err)
	}
	return nil
}

// GetSession retrieves a session by ID
func (d *DB) GetSession(id string) (*models.Session, error) {
	session := &models.Session{}
	err := d.QueryRow(
		`SELECT id, user_id, expires_at, created_at FROM sessions WHERE id = ?`,
		id,
	).Scan(&session.ID, &session.UserID, &session.ExpiresAt, &session.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("session not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	return session, nil
}

// DeleteSession deletes a session by ID
func (d *DB) DeleteSession(id string) error {
	_, err := d.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// DeleteExpiredSessions deletes all expired sessions
func (d *DB) DeleteExpiredSessions() (int64, error) {
	result, err := d.Exec(
		`DELETE FROM sessions WHERE expires_at < ?`,
		time.Now(),
	)
	if err != nil {
		return 0, fmt.Errorf("failed to delete expired sessions: %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get rows affected: %w", err)
	}
	return count, nil
}

// DeleteUserSessions deletes all sessions for a specific user
func (d *DB) DeleteUserSessions(userID int64) error {
	_, err := d.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user sessions: %w", err)
	}
	return nil
}
