package db

import (
	"database/sql"
	"fmt"
	"time"

	"go-github-tracker/internal/crypto"
	"go-github-tracker/internal/models"
)

// CreateIntegration creates a new integration with encrypted token
func (d *DB) CreateIntegration(integration *models.Integration, plainToken string, encryptor *crypto.TokenEncryptor) error {
	encrypted, err := encryptor.Encrypt(plainToken)
	if err != nil {
		return fmt.Errorf("failed to encrypt token: %w", err)
	}

	result, err := d.Exec(`
		INSERT INTO integrations (provider_type, name, base_url, encrypted_token, is_active)
		VALUES (?, ?, ?, ?, ?)
	`, integration.ProviderType, integration.Name, integration.BaseURL, encrypted, integration.IsActive)
	if err != nil {
		return fmt.Errorf("failed to create integration: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get integration id: %w", err)
	}
	integration.ID = id
	return nil
}

// GetIntegration retrieves an integration by ID
func (d *DB) GetIntegration(id int64) (*models.Integration, error) {
	var integration models.Integration
	var createdAt, updatedAt sql.NullTime

	err := d.QueryRow(`
		SELECT id, provider_type, name, base_url, encrypted_token, is_active, created_at, updated_at
		FROM integrations WHERE id = ?
	`, id).Scan(
		&integration.ID,
		&integration.ProviderType,
		&integration.Name,
		&integration.BaseURL,
		&integration.EncryptedToken,
		&integration.IsActive,
		&createdAt,
		&updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get integration: %w", err)
	}

	if createdAt.Valid {
		integration.CreatedAt = &createdAt.Time
	}
	if updatedAt.Valid {
		integration.UpdatedAt = &updatedAt.Time
	}

	return &integration, nil
}

// ListIntegrations retrieves all integrations
func (d *DB) ListIntegrations() ([]models.Integration, error) {
	rows, err := d.Query(`
		SELECT id, provider_type, name, base_url, encrypted_token, is_active, created_at, updated_at
		FROM integrations ORDER BY provider_type
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query integrations: %w", err)
	}
	defer rows.Close()

	var integrations []models.Integration
	for rows.Next() {
		var integration models.Integration
		var createdAt, updatedAt sql.NullTime

		if err := rows.Scan(
			&integration.ID,
			&integration.ProviderType,
			&integration.Name,
			&integration.BaseURL,
			&integration.EncryptedToken,
			&integration.IsActive,
			&createdAt,
			&updatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan integration: %w", err)
		}

		if createdAt.Valid {
			integration.CreatedAt = &createdAt.Time
		}
		if updatedAt.Valid {
			integration.UpdatedAt = &updatedAt.Time
		}

		integrations = append(integrations, integration)
	}

	return integrations, rows.Err()
}

// GetActiveIntegrationByType retrieves the active integration for a specific provider type
func (d *DB) GetActiveIntegrationByType(providerType string) (*models.Integration, error) {
	var integration models.Integration
	var createdAt, updatedAt sql.NullTime

	err := d.QueryRow(`
		SELECT id, provider_type, name, base_url, encrypted_token, is_active, created_at, updated_at
		FROM integrations WHERE provider_type = ? AND is_active = 1
	`, providerType).Scan(
		&integration.ID,
		&integration.ProviderType,
		&integration.Name,
		&integration.BaseURL,
		&integration.EncryptedToken,
		&integration.IsActive,
		&createdAt,
		&updatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get integration: %w", err)
	}

	if createdAt.Valid {
		integration.CreatedAt = &createdAt.Time
	}
	if updatedAt.Valid {
		integration.UpdatedAt = &updatedAt.Time
	}

	return &integration, nil
}

// UpdateIntegration updates an existing integration
func (d *DB) UpdateIntegration(integration *models.Integration, plainToken *string, encryptor *crypto.TokenEncryptor) error {
	now := time.Now()

	if plainToken != nil {
		encrypted, err := encryptor.Encrypt(*plainToken)
		if err != nil {
			return fmt.Errorf("failed to encrypt token: %w", err)
		}
		_, err = d.Exec(`
			UPDATE integrations
			SET name = ?, base_url = ?, encrypted_token = ?, is_active = ?, updated_at = ?
			WHERE id = ?
		`, integration.Name, integration.BaseURL, encrypted, integration.IsActive, now, integration.ID)
		if err != nil {
			return fmt.Errorf("failed to update integration: %w", err)
		}
	} else {
		_, err := d.Exec(`
			UPDATE integrations
			SET name = ?, base_url = ?, is_active = ?, updated_at = ?
			WHERE id = ?
		`, integration.Name, integration.BaseURL, integration.IsActive, now, integration.ID)
		if err != nil {
			return fmt.Errorf("failed to update integration: %w", err)
		}
	}

	integration.UpdatedAt = &now
	return nil
}

// DeleteIntegration deletes an integration by ID
func (d *DB) DeleteIntegration(id int64) error {
	result, err := d.Exec("DELETE FROM integrations WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete integration: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

// DecryptToken decrypts an integration's token
func (d *DB) DecryptToken(integration *models.Integration, encryptor *crypto.TokenEncryptor) (string, error) {
	if integration.EncryptedToken == "" {
		return "", nil
	}
	return encryptor.Decrypt(integration.EncryptedToken)
}
