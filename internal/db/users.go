// internal/db/users.go
package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateUser creates a new user
func (d *DB) CreateUser(user *models.User) error {
	result, err := d.Exec(
		`INSERT INTO users (username, password_hash, email, role) VALUES (?, ?, ?, ?)`,
		user.Username, user.PasswordHash, user.Email, user.Role,
	)
	if err != nil {
		return fmt.Errorf("failed to insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	user.ID = id
	return nil
}

// GetUser retrieves a user by ID
func (d *DB) GetUser(id int64) (*models.User, error) {
	user := &models.User{}
	err := d.QueryRow(
		`SELECT id, username, password_hash, email, role, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// GetUserByUsername retrieves a user by username
func (d *DB) GetUserByUsername(username string) (*models.User, error) {
	user := &models.User{}
	err := d.QueryRow(
		`SELECT id, username, password_hash, email, role, created_at FROM users WHERE username = ?`,
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}

// ListUsers returns all users
func (d *DB) ListUsers() ([]*models.User, error) {
	rows, err := d.Query(
		`SELECT id, username, password_hash, email, role, created_at FROM users ORDER BY username`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		user := &models.User{}
		if err := rows.Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, user)
	}
	return users, nil
}

// DeleteUser deletes a user
func (d *DB) DeleteUser(id int64) error {
	_, err := d.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// GetUserByEmail retrieves a user by email (case-insensitive)
func (d *DB) GetUserByEmail(email string) (*models.User, error) {
	user := &models.User{}
	err := d.QueryRow(
		`SELECT id, username, password_hash, email, role, created_at FROM users WHERE LOWER(email) = LOWER(?)`,
		email,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.Email, &user.Role, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return user, nil
}
