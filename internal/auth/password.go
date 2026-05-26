package auth

import (
	"go-github-tracker/internal/crypto"
)

// HashPassword hashes a plaintext password using bcrypt
func HashPassword(password string) (string, error) {
	return crypto.HashPassword(password)
}

// CheckPassword compares a plaintext password with a hash
func CheckPassword(password, hash string) bool {
	return crypto.CheckPassword(password, hash)
}

// ValidatePassword checks password meets minimum requirements
func ValidatePassword(password string) error {
	return crypto.ValidatePassword(password)
}
