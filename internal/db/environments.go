package db

import (
	"database/sql"
	"fmt"

	"go-github-tracker/internal/models"
)

// CreateEnvironment inserts a new environment and sets the ID
func (d *DB) CreateEnvironment(env *models.Environment) error {
	result, err := d.Exec(
		"INSERT INTO environments (repository_id, name, display_order, auth_type, auth_user, auth_pass) VALUES (?, ?, ?, ?, ?, ?)",
		env.RepositoryID, env.Name, env.DisplayOrder, env.AuthType, env.AuthUser, env.AuthPass,
	)
	if err != nil {
		return fmt.Errorf("failed to create environment: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	env.ID = id
	return nil
}

// ListEnvironmentsByRepository returns all environments for a repository, ordered by display_order
func (d *DB) ListEnvironmentsByRepository(repoID int64) ([]models.Environment, error) {
	rows, err := d.Query(
		"SELECT id, repository_id, name, display_order, auth_type, auth_user, auth_pass FROM environments WHERE repository_id = ? ORDER BY display_order",
		repoID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list environments: %w", err)
	}
	defer rows.Close()

	var envs []models.Environment
	for rows.Next() {
		var env models.Environment
		if err := rows.Scan(&env.ID, &env.RepositoryID, &env.Name, &env.DisplayOrder, &env.AuthType, &env.AuthUser, &env.AuthPass); err != nil {
			return nil, fmt.Errorf("failed to scan environment: %w", err)
		}
		envs = append(envs, env)
	}
	return envs, nil
}

// DeleteEnvironment removes an environment by ID
func (d *DB) DeleteEnvironment(id int64) error {
	_, err := d.Exec("DELETE FROM environments WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete environment: %w", err)
	}
	return nil
}

// GetEnvironmentByName fetches an environment by repository ID and name
func (d *DB) GetEnvironmentByName(repoID int64, name string) (*models.Environment, error) {
	env := &models.Environment{}
	err := d.QueryRow(
		"SELECT id, repository_id, name, display_order, auth_type, auth_user, auth_pass FROM environments WHERE repository_id = ? AND name = ?",
		repoID, name,
	).Scan(&env.ID, &env.RepositoryID, &env.Name, &env.DisplayOrder, &env.AuthType, &env.AuthUser, &env.AuthPass)

	if err == sql.ErrNoRows {
		return nil, nil // Environment not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get environment: %w", err)
	}
	return env, nil
}

// UpdateEnvironmentAuth updates the authentication settings for an environment
func (d *DB) UpdateEnvironmentAuth(id int64, authType, authUser, authPass string) error {
	_, err := d.Exec(
		"UPDATE environments SET auth_type = ?, auth_user = ?, auth_pass = ? WHERE id = ?",
		authType, authUser, authPass, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update environment auth: %w", err)
	}
	return nil
}

// UpdateEnvironment updates an environment's name and display order
func (d *DB) UpdateEnvironment(env *models.Environment) error {
	_, err := d.Exec(
		"UPDATE environments SET name = ?, display_order = ? WHERE id = ?",
		env.Name, env.DisplayOrder, env.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update environment: %w", err)
	}
	return nil
}

// GetEnvironment fetches an environment by ID
func (d *DB) GetEnvironment(id int64) (*models.Environment, error) {
	env := &models.Environment{}
	err := d.QueryRow(
		"SELECT id, repository_id, name, display_order, auth_type, auth_user, auth_pass FROM environments WHERE id = ?",
		id,
	).Scan(&env.ID, &env.RepositoryID, &env.Name, &env.DisplayOrder, &env.AuthType, &env.AuthUser, &env.AuthPass)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get environment: %w", err)
	}
	return env, nil
}

// UpdateEnvironmentOrders updates the display order of multiple environments
func (d *DB) UpdateEnvironmentOrders(orders map[int64]int) error {
	for id, order := range orders {
		_, err := d.Exec("UPDATE environments SET display_order = ? WHERE id = ?", order, id)
		if err != nil {
			return fmt.Errorf("failed to update environment order: %w", err)
		}
	}
	return nil
}
