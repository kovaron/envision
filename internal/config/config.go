// Package config provides configuration management for Envision.
//
// Configuration is loaded in the following priority order:
//  1. ENVISION_* environment variables (highest)
//  2. YAML configuration file values
//  3. Built-in defaults (lowest)
//
// The YAML file supports environment variable expansion using ${VAR_NAME} syntax.
//
// Example usage:
//
//	cfg, err := config.Load("envision.yaml")
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	if cfg.IsGoogleAuthEnabled() {
//	    // Setup Google OAuth
//	}
package config

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the application configuration
type Config struct {
	Server    ServerConfig    `yaml:"server"`
	Database  DatabaseConfig  `yaml:"database"`
	Auth      AuthConfig      `yaml:"auth"`
	Providers ProvidersConfig `yaml:"providers"`
	Polling   PollingConfig   `yaml:"polling"`
	Security  SecurityConfig  `yaml:"security"`
}

// ServerConfig holds HTTP server settings
type ServerConfig struct {
	Port    int    `yaml:"port"`
	BaseURL string `yaml:"base_url"`
}

// DatabaseConfig holds database settings
type DatabaseConfig struct {
	Path string `yaml:"path"`
}

// AuthConfig holds authentication settings
type AuthConfig struct {
	Password PasswordAuthConfig `yaml:"password"`
	Google   GoogleAuthConfig   `yaml:"google"`
}

// PasswordAuthConfig holds password auth settings
type PasswordAuthConfig struct {
	Enabled       bool   `yaml:"enabled"`
	AdminUsername string `yaml:"admin_username"`
	AdminPassword string `yaml:"admin_password"`
}

// GoogleAuthConfig holds Google OAuth settings
type GoogleAuthConfig struct {
	Enabled        bool     `yaml:"enabled"`
	ClientID       string   `yaml:"client_id"`
	ClientSecret   string   `yaml:"client_secret"`
	AllowedDomains []string `yaml:"allowed_domains"`
}

// ProvidersConfig holds git provider settings
type ProvidersConfig struct {
	GitHub GitHubConfig `yaml:"github"`
	GitLab GitLabConfig `yaml:"gitlab"`
}

// GitHubConfig holds GitHub provider settings
type GitHubConfig struct {
	Token string `yaml:"token"`
}

// GitLabConfig holds GitLab provider settings
type GitLabConfig struct {
	Enabled bool   `yaml:"enabled"`
	Token   string `yaml:"token"`
	URL     string `yaml:"url"`
}

// PollingConfig holds background polling settings
type PollingConfig struct {
	Enabled  bool   `yaml:"enabled"`
	Interval string `yaml:"interval"`
}

// SecurityConfig holds security settings
type SecurityConfig struct {
	EncryptionKey string `yaml:"encryption_key"`
}

// defaultConfig returns the default configuration
func defaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:    8080,
			BaseURL: "http://localhost:8080",
		},
		Database: DatabaseConfig{
			Path: "./data/envision.db",
		},
		Auth: AuthConfig{
			Password: PasswordAuthConfig{
				Enabled:       true,
				AdminUsername: "admin",
			},
			Google: GoogleAuthConfig{
				Enabled: false,
			},
		},
		Providers: ProvidersConfig{
			GitLab: GitLabConfig{
				URL: "https://gitlab.com",
			},
		},
		Polling: PollingConfig{
			Enabled:  true,
			Interval: "5m",
		},
	}
}

// envVarPattern matches ${VAR_NAME} patterns
var envVarPattern = regexp.MustCompile(`\$\{([^}]+)\}`)

// expandEnvVars expands ${VAR_NAME} patterns in a string
func expandEnvVars(s string) string {
	return envVarPattern.ReplaceAllStringFunc(s, func(match string) string {
		// Extract variable name from ${VAR_NAME}
		varName := match[2 : len(match)-1]
		return os.Getenv(varName)
	})
}

// expandEnvVarsInYAML recursively expands env vars in YAML content
func expandEnvVarsInYAML(content []byte) []byte {
	return []byte(expandEnvVars(string(content)))
}

// Load loads configuration from a file path
// Priority: ENVISION_* env vars > config file values > defaults
func Load(path string) (*Config, error) {
	cfg := defaultConfig()

	// Try to load config file if path provided and exists
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				// File doesn't exist, use defaults
				applyEnvOverrides(cfg)
				return cfg, nil
			}
			return nil, err
		}

		// Expand ${VAR_NAME} patterns before parsing
		data = expandEnvVarsInYAML(data)

		// Parse YAML into config
		if err := yaml.Unmarshal(data, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse configuration file: %w", err)
		}
	}

	// Apply ENVISION_* environment variable overrides
	applyEnvOverrides(cfg)

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

// applyEnvOverrides applies ENVISION_* environment variable overrides
func applyEnvOverrides(cfg *Config) {
	// Server overrides
	if v := os.Getenv("ENVISION_SERVER_PORT"); v != "" {
		if port, err := strconv.Atoi(v); err == nil {
			cfg.Server.Port = port
		}
	}
	if v := os.Getenv("ENVISION_SERVER_BASE_URL"); v != "" {
		cfg.Server.BaseURL = v
	}

	// Database overrides
	if v := os.Getenv("ENVISION_DATABASE_PATH"); v != "" {
		cfg.Database.Path = v
	}

	// Auth overrides
	if v := os.Getenv("ENVISION_AUTH_PASSWORD_ENABLED"); v != "" {
		cfg.Auth.Password.Enabled = strings.ToLower(v) == "true"
	}
	if v := os.Getenv("ENVISION_AUTH_PASSWORD_ADMIN_USERNAME"); v != "" {
		cfg.Auth.Password.AdminUsername = v
	}
	if v := os.Getenv("ENVISION_AUTH_PASSWORD_ADMIN_PASSWORD"); v != "" {
		cfg.Auth.Password.AdminPassword = v
	}
	if v := os.Getenv("ENVISION_AUTH_GOOGLE_ENABLED"); v != "" {
		cfg.Auth.Google.Enabled = strings.ToLower(v) == "true"
	}
	if v := os.Getenv("ENVISION_AUTH_GOOGLE_CLIENT_ID"); v != "" {
		cfg.Auth.Google.ClientID = v
	}
	if v := os.Getenv("ENVISION_AUTH_GOOGLE_CLIENT_SECRET"); v != "" {
		cfg.Auth.Google.ClientSecret = v
	}

	// Provider overrides
	if v := os.Getenv("ENVISION_PROVIDERS_GITHUB_TOKEN"); v != "" {
		cfg.Providers.GitHub.Token = v
	}
	if v := os.Getenv("ENVISION_PROVIDERS_GITLAB_ENABLED"); v != "" {
		cfg.Providers.GitLab.Enabled = strings.ToLower(v) == "true"
	}
	if v := os.Getenv("ENVISION_PROVIDERS_GITLAB_TOKEN"); v != "" {
		cfg.Providers.GitLab.Token = v
	}
	if v := os.Getenv("ENVISION_PROVIDERS_GITLAB_URL"); v != "" {
		cfg.Providers.GitLab.URL = v
	}

	// Polling overrides
	if v := os.Getenv("ENVISION_POLLING_ENABLED"); v != "" {
		cfg.Polling.Enabled = strings.ToLower(v) == "true"
	}
	if v := os.Getenv("ENVISION_POLLING_INTERVAL"); v != "" {
		cfg.Polling.Interval = v
	}

	// Security overrides
	if v := os.Getenv("ENVISION_SECURITY_ENCRYPTION_KEY"); v != "" {
		cfg.Security.EncryptionKey = v
	}
}

// GetPollingDuration parses the polling interval as a duration
func (c *Config) GetPollingDuration() (time.Duration, error) {
	return time.ParseDuration(c.Polling.Interval)
}

// IsPasswordAuthEnabled returns true if password auth is properly configured
func (c *Config) IsPasswordAuthEnabled() bool {
	return c.Auth.Password.Enabled
}

// IsGoogleAuthEnabled returns true if Google OAuth is properly configured
func (c *Config) IsGoogleAuthEnabled() bool {
	return c.Auth.Google.Enabled && c.Auth.Google.ClientID != "" && c.Auth.Google.ClientSecret != ""
}

// Validate checks configuration for errors and returns an error if invalid.
// This is called automatically by Load() but can also be called manually
// after modifying configuration values.
func (c *Config) Validate() error {
	// Validate port range
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("server port must be between 1 and 65535, got %d", c.Server.Port)
	}

	// Validate polling interval format
	if _, err := time.ParseDuration(c.Polling.Interval); err != nil {
		return fmt.Errorf("invalid polling interval '%s': %w", c.Polling.Interval, err)
	}

	// Validate encryption key length if provided
	if c.Security.EncryptionKey != "" && len(c.Security.EncryptionKey) != 32 {
		return fmt.Errorf("encryption_key must be exactly 32 bytes, got %d", len(c.Security.EncryptionKey))
	}

	return nil
}
