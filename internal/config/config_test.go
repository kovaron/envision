package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_DefaultValues(t *testing.T) {
	// RED: Test that defaults are applied when no config file exists
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Server defaults
	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d, want 8080", cfg.Server.Port)
	}
	if cfg.Server.BaseURL != "http://localhost:8080" {
		t.Errorf("Server.BaseURL = %q, want %q", cfg.Server.BaseURL, "http://localhost:8080")
	}

	// Database defaults
	if cfg.Database.Path != "./data/envision.db" {
		t.Errorf("Database.Path = %q, want %q", cfg.Database.Path, "./data/envision.db")
	}

	// Auth defaults
	if cfg.Auth.Password.Enabled != true {
		t.Errorf("Auth.Password.Enabled = %v, want true", cfg.Auth.Password.Enabled)
	}
	if cfg.Auth.Password.AdminUsername != "admin" {
		t.Errorf("Auth.Password.AdminUsername = %q, want %q", cfg.Auth.Password.AdminUsername, "admin")
	}
	if cfg.Auth.Google.Enabled != false {
		t.Errorf("Auth.Google.Enabled = %v, want false", cfg.Auth.Google.Enabled)
	}

	// Polling defaults
	if cfg.Polling.Enabled != true {
		t.Errorf("Polling.Enabled = %v, want true", cfg.Polling.Enabled)
	}
	if cfg.Polling.Interval != "5m" {
		t.Errorf("Polling.Interval = %q, want %q", cfg.Polling.Interval, "5m")
	}
}

func TestLoad_FromYAMLFile(t *testing.T) {
	// RED: Test loading config from YAML file
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	yamlContent := `
server:
  port: 9000
  base_url: "https://envision.example.com"

database:
  path: "/var/lib/envision/data.db"

auth:
  password:
    enabled: true
    admin_username: "superuser"
    admin_password: "secret123"
  google:
    enabled: true
    client_id: "google-client-id"
    client_secret: "google-secret"
    allowed_domains:
      - "example.com"
      - "test.org"

providers:
  github:
    token: "ghp_test123"
  gitlab:
    enabled: true
    token: "glpat-test456"
    url: "https://gitlab.example.com"

polling:
  enabled: false
  interval: "10m"

security:
  encryption_key: "32-byte-encryption-key-here!!!!!"
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify server config
	if cfg.Server.Port != 9000 {
		t.Errorf("Server.Port = %d, want 9000", cfg.Server.Port)
	}
	if cfg.Server.BaseURL != "https://envision.example.com" {
		t.Errorf("Server.BaseURL = %q, want %q", cfg.Server.BaseURL, "https://envision.example.com")
	}

	// Verify database config
	if cfg.Database.Path != "/var/lib/envision/data.db" {
		t.Errorf("Database.Path = %q, want %q", cfg.Database.Path, "/var/lib/envision/data.db")
	}

	// Verify auth config
	if cfg.Auth.Password.AdminUsername != "superuser" {
		t.Errorf("Auth.Password.AdminUsername = %q, want %q", cfg.Auth.Password.AdminUsername, "superuser")
	}
	if cfg.Auth.Password.AdminPassword != "secret123" {
		t.Errorf("Auth.Password.AdminPassword = %q, want %q", cfg.Auth.Password.AdminPassword, "secret123")
	}
	if cfg.Auth.Google.Enabled != true {
		t.Errorf("Auth.Google.Enabled = %v, want true", cfg.Auth.Google.Enabled)
	}
	if cfg.Auth.Google.ClientID != "google-client-id" {
		t.Errorf("Auth.Google.ClientID = %q, want %q", cfg.Auth.Google.ClientID, "google-client-id")
	}
	if len(cfg.Auth.Google.AllowedDomains) != 2 {
		t.Errorf("len(Auth.Google.AllowedDomains) = %d, want 2", len(cfg.Auth.Google.AllowedDomains))
	}

	// Verify providers
	if cfg.Providers.GitHub.Token != "ghp_test123" {
		t.Errorf("Providers.GitHub.Token = %q, want %q", cfg.Providers.GitHub.Token, "ghp_test123")
	}
	if cfg.Providers.GitLab.Enabled != true {
		t.Errorf("Providers.GitLab.Enabled = %v, want true", cfg.Providers.GitLab.Enabled)
	}
	if cfg.Providers.GitLab.URL != "https://gitlab.example.com" {
		t.Errorf("Providers.GitLab.URL = %q, want %q", cfg.Providers.GitLab.URL, "https://gitlab.example.com")
	}

	// Verify polling
	if cfg.Polling.Enabled != false {
		t.Errorf("Polling.Enabled = %v, want false", cfg.Polling.Enabled)
	}
	if cfg.Polling.Interval != "10m" {
		t.Errorf("Polling.Interval = %q, want %q", cfg.Polling.Interval, "10m")
	}

	// Verify security
	if cfg.Security.EncryptionKey != "32-byte-encryption-key-here!!!!!" {
		t.Errorf("Security.EncryptionKey = %q, want %q", cfg.Security.EncryptionKey, "32-byte-encryption-key-here!!!!!")
	}
}

func TestLoad_EnvironmentVariableExpansion(t *testing.T) {
	// RED: Test ${VAR_NAME} expansion in YAML values
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	yamlContent := `
server:
  port: 8080
  base_url: "${BASE_URL}"

auth:
  password:
    admin_password: "${ADMIN_PASSWORD}"
  google:
    client_id: "${GOOGLE_CLIENT_ID}"
    client_secret: "${GOOGLE_CLIENT_SECRET}"

providers:
  github:
    token: "${GITHUB_TOKEN}"

security:
  encryption_key: "${ENCRYPTION_KEY}"
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Set environment variables
	os.Setenv("BASE_URL", "https://env.example.com")
	os.Setenv("ADMIN_PASSWORD", "env-admin-pass")
	os.Setenv("GOOGLE_CLIENT_ID", "env-google-id")
	os.Setenv("GOOGLE_CLIENT_SECRET", "env-google-secret")
	os.Setenv("GITHUB_TOKEN", "ghp_from_env")
	os.Setenv("ENCRYPTION_KEY", "env-encryption-key-32-bytes!!!!!")
	defer func() {
		os.Unsetenv("BASE_URL")
		os.Unsetenv("ADMIN_PASSWORD")
		os.Unsetenv("GOOGLE_CLIENT_ID")
		os.Unsetenv("GOOGLE_CLIENT_SECRET")
		os.Unsetenv("GITHUB_TOKEN")
		os.Unsetenv("ENCRYPTION_KEY")
	}()

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.BaseURL != "https://env.example.com" {
		t.Errorf("Server.BaseURL = %q, want %q", cfg.Server.BaseURL, "https://env.example.com")
	}
	if cfg.Auth.Password.AdminPassword != "env-admin-pass" {
		t.Errorf("Auth.Password.AdminPassword = %q, want %q", cfg.Auth.Password.AdminPassword, "env-admin-pass")
	}
	if cfg.Auth.Google.ClientID != "env-google-id" {
		t.Errorf("Auth.Google.ClientID = %q, want %q", cfg.Auth.Google.ClientID, "env-google-id")
	}
	if cfg.Providers.GitHub.Token != "ghp_from_env" {
		t.Errorf("Providers.GitHub.Token = %q, want %q", cfg.Providers.GitHub.Token, "ghp_from_env")
	}
	if cfg.Security.EncryptionKey != "env-encryption-key-32-bytes!!!!!" {
		t.Errorf("Security.EncryptionKey = %q, want %q", cfg.Security.EncryptionKey, "env-encryption-key-32-bytes!!!!!")
	}
}

func TestLoad_EnvironmentVariableOverride(t *testing.T) {
	// RED: Test that ENVISION_* env vars override config file values
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	yamlContent := `
server:
  port: 8080
  base_url: "http://config.example.com"

polling:
  interval: "5m"
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Set override environment variables
	os.Setenv("ENVISION_SERVER_PORT", "9999")
	os.Setenv("ENVISION_SERVER_BASE_URL", "https://override.example.com")
	os.Setenv("ENVISION_POLLING_INTERVAL", "15m")
	defer func() {
		os.Unsetenv("ENVISION_SERVER_PORT")
		os.Unsetenv("ENVISION_SERVER_BASE_URL")
		os.Unsetenv("ENVISION_POLLING_INTERVAL")
	}()

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Server.Port != 9999 {
		t.Errorf("Server.Port = %d, want 9999", cfg.Server.Port)
	}
	if cfg.Server.BaseURL != "https://override.example.com" {
		t.Errorf("Server.BaseURL = %q, want %q", cfg.Server.BaseURL, "https://override.example.com")
	}
	if cfg.Polling.Interval != "15m" {
		t.Errorf("Polling.Interval = %q, want %q", cfg.Polling.Interval, "15m")
	}
}

func TestLoad_MissingEnvVarExpansion(t *testing.T) {
	// RED: Test that missing env vars result in empty string (not ${VAR})
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	yamlContent := `
providers:
  github:
    token: "${NONEXISTENT_TOKEN}"
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	// Ensure env var doesn't exist
	os.Unsetenv("NONEXISTENT_TOKEN")

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Providers.GitHub.Token != "" {
		t.Errorf("Providers.GitHub.Token = %q, want empty string", cfg.Providers.GitHub.Token)
	}
}

func TestLoad_InvalidYAML(t *testing.T) {
	// RED: Test that invalid YAML returns error
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	invalidYAML := `
server:
  port: "not a number"
  invalid yaml here
    missing colon
`
	if err := os.WriteFile(configPath, []byte(invalidYAML), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Error("Load() expected error for invalid YAML, got nil")
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	// RED: Test that missing file returns defaults (not error)
	cfg, err := Load("/nonexistent/path/envision.yaml")
	if err != nil {
		t.Fatalf("Load() error = %v, want nil (should use defaults)", err)
	}

	// Should have default values
	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d, want 8080 (default)", cfg.Server.Port)
	}
}

func TestLoad_PartialConfig(t *testing.T) {
	// RED: Test that partial config merges with defaults
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	// Only specify server port, everything else should be default
	yamlContent := `
server:
  port: 3000
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	cfg, err := Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Specified value
	if cfg.Server.Port != 3000 {
		t.Errorf("Server.Port = %d, want 3000", cfg.Server.Port)
	}

	// Default values for unspecified fields
	if cfg.Server.BaseURL != "http://localhost:8080" {
		t.Errorf("Server.BaseURL = %q, want default", cfg.Server.BaseURL)
	}
	if cfg.Database.Path != "./data/envision.db" {
		t.Errorf("Database.Path = %q, want default", cfg.Database.Path)
	}
	if cfg.Polling.Interval != "5m" {
		t.Errorf("Polling.Interval = %q, want default", cfg.Polling.Interval)
	}
}

func TestConfig_GetPollingDuration(t *testing.T) {
	// RED: Test parsing polling interval string to duration
	cfg := &Config{
		Polling: PollingConfig{
			Interval: "5m",
		},
	}

	d, err := cfg.GetPollingDuration()
	if err != nil {
		t.Fatalf("GetPollingDuration() error = %v", err)
	}

	if d.Minutes() != 5 {
		t.Errorf("GetPollingDuration() = %v, want 5m", d)
	}
}

func TestConfig_GetPollingDuration_InvalidFormat(t *testing.T) {
	// RED: Test invalid duration format
	cfg := &Config{
		Polling: PollingConfig{
			Interval: "invalid",
		},
	}

	_, err := cfg.GetPollingDuration()
	if err == nil {
		t.Error("GetPollingDuration() expected error for invalid format, got nil")
	}
}

func TestConfig_IsPasswordAuthEnabled(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		want    bool
	}{
		{
			name: "enabled with password",
			cfg: Config{
				Auth: AuthConfig{
					Password: PasswordAuthConfig{
						Enabled:       true,
						AdminPassword: "secret",
					},
				},
			},
			want: true,
		},
		{
			name: "disabled",
			cfg: Config{
				Auth: AuthConfig{
					Password: PasswordAuthConfig{
						Enabled: false,
					},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.IsPasswordAuthEnabled(); got != tt.want {
				t.Errorf("IsPasswordAuthEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_IsGoogleAuthEnabled(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want bool
	}{
		{
			name: "enabled with credentials",
			cfg: Config{
				Auth: AuthConfig{
					Google: GoogleAuthConfig{
						Enabled:      true,
						ClientID:     "client-id",
						ClientSecret: "client-secret",
					},
				},
			},
			want: true,
		},
		{
			name: "disabled",
			cfg: Config{
				Auth: AuthConfig{
					Google: GoogleAuthConfig{
						Enabled: false,
					},
				},
			},
			want: false,
		},
		{
			name: "enabled but missing client_id",
			cfg: Config{
				Auth: AuthConfig{
					Google: GoogleAuthConfig{
						Enabled:      true,
						ClientSecret: "secret",
					},
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.cfg.IsGoogleAuthEnabled(); got != tt.want {
				t.Errorf("IsGoogleAuthEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoad_AllEnvOverrides(t *testing.T) {
	// Test all ENVISION_* environment variable overrides
	envVars := map[string]string{
		"ENVISION_SERVER_PORT":                 "3000",
		"ENVISION_SERVER_BASE_URL":             "https://test.example.com",
		"ENVISION_DATABASE_PATH":               "/custom/path.db",
		"ENVISION_AUTH_PASSWORD_ENABLED":       "false",
		"ENVISION_AUTH_PASSWORD_ADMIN_USERNAME": "testadmin",
		"ENVISION_AUTH_PASSWORD_ADMIN_PASSWORD": "testpass",
		"ENVISION_AUTH_GOOGLE_ENABLED":         "true",
		"ENVISION_AUTH_GOOGLE_CLIENT_ID":       "google-id",
		"ENVISION_AUTH_GOOGLE_CLIENT_SECRET":   "google-secret",
		"ENVISION_PROVIDERS_GITHUB_TOKEN":      "ghp_test",
		"ENVISION_PROVIDERS_GITLAB_ENABLED":    "true",
		"ENVISION_PROVIDERS_GITLAB_TOKEN":      "glpat-test",
		"ENVISION_PROVIDERS_GITLAB_URL":        "https://gitlab.test.com",
		"ENVISION_POLLING_ENABLED":             "false",
		"ENVISION_POLLING_INTERVAL":            "30m",
		"ENVISION_SECURITY_ENCRYPTION_KEY":     "test-encryption-key-32-bytes!!!!",
	}

	// Set all env vars
	for k, v := range envVars {
		os.Setenv(k, v)
	}
	defer func() {
		for k := range envVars {
			os.Unsetenv(k)
		}
	}()

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Verify all overrides
	if cfg.Server.Port != 3000 {
		t.Errorf("Server.Port = %d, want 3000", cfg.Server.Port)
	}
	if cfg.Server.BaseURL != "https://test.example.com" {
		t.Errorf("Server.BaseURL = %q, want %q", cfg.Server.BaseURL, "https://test.example.com")
	}
	if cfg.Database.Path != "/custom/path.db" {
		t.Errorf("Database.Path = %q, want %q", cfg.Database.Path, "/custom/path.db")
	}
	if cfg.Auth.Password.Enabled != false {
		t.Errorf("Auth.Password.Enabled = %v, want false", cfg.Auth.Password.Enabled)
	}
	if cfg.Auth.Password.AdminUsername != "testadmin" {
		t.Errorf("Auth.Password.AdminUsername = %q, want %q", cfg.Auth.Password.AdminUsername, "testadmin")
	}
	if cfg.Auth.Password.AdminPassword != "testpass" {
		t.Errorf("Auth.Password.AdminPassword = %q, want %q", cfg.Auth.Password.AdminPassword, "testpass")
	}
	if cfg.Auth.Google.Enabled != true {
		t.Errorf("Auth.Google.Enabled = %v, want true", cfg.Auth.Google.Enabled)
	}
	if cfg.Auth.Google.ClientID != "google-id" {
		t.Errorf("Auth.Google.ClientID = %q, want %q", cfg.Auth.Google.ClientID, "google-id")
	}
	if cfg.Auth.Google.ClientSecret != "google-secret" {
		t.Errorf("Auth.Google.ClientSecret = %q, want %q", cfg.Auth.Google.ClientSecret, "google-secret")
	}
	if cfg.Providers.GitHub.Token != "ghp_test" {
		t.Errorf("Providers.GitHub.Token = %q, want %q", cfg.Providers.GitHub.Token, "ghp_test")
	}
	if cfg.Providers.GitLab.Enabled != true {
		t.Errorf("Providers.GitLab.Enabled = %v, want true", cfg.Providers.GitLab.Enabled)
	}
	if cfg.Providers.GitLab.Token != "glpat-test" {
		t.Errorf("Providers.GitLab.Token = %q, want %q", cfg.Providers.GitLab.Token, "glpat-test")
	}
	if cfg.Providers.GitLab.URL != "https://gitlab.test.com" {
		t.Errorf("Providers.GitLab.URL = %q, want %q", cfg.Providers.GitLab.URL, "https://gitlab.test.com")
	}
	if cfg.Polling.Enabled != false {
		t.Errorf("Polling.Enabled = %v, want false", cfg.Polling.Enabled)
	}
	if cfg.Polling.Interval != "30m" {
		t.Errorf("Polling.Interval = %q, want %q", cfg.Polling.Interval, "30m")
	}
	if cfg.Security.EncryptionKey != "test-encryption-key-32-bytes!!!!" {
		t.Errorf("Security.EncryptionKey = %q, want %q", cfg.Security.EncryptionKey, "test-encryption-key-32-bytes!!!!")
	}
}

func TestLoad_InvalidPortIgnored(t *testing.T) {
	// Test that invalid port value is ignored
	os.Setenv("ENVISION_SERVER_PORT", "not-a-number")
	defer os.Unsetenv("ENVISION_SERVER_PORT")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	// Should keep default port
	if cfg.Server.Port != 8080 {
		t.Errorf("Server.Port = %d, want 8080 (default)", cfg.Server.Port)
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config with defaults",
			cfg: Config{
				Server:  ServerConfig{Port: 8080},
				Polling: PollingConfig{Interval: "5m"},
			},
			wantErr: false,
		},
		{
			name: "valid config with encryption key",
			cfg: Config{
				Server:   ServerConfig{Port: 8080},
				Polling:  PollingConfig{Interval: "5m"},
				Security: SecurityConfig{EncryptionKey: "12345678901234567890123456789012"},
			},
			wantErr: false,
		},
		{
			name: "invalid port too low",
			cfg: Config{
				Server:  ServerConfig{Port: 0},
				Polling: PollingConfig{Interval: "5m"},
			},
			wantErr: true,
			errMsg:  "server port must be between 1 and 65535",
		},
		{
			name: "invalid port too high",
			cfg: Config{
				Server:  ServerConfig{Port: 70000},
				Polling: PollingConfig{Interval: "5m"},
			},
			wantErr: true,
			errMsg:  "server port must be between 1 and 65535",
		},
		{
			name: "invalid polling interval",
			cfg: Config{
				Server:  ServerConfig{Port: 8080},
				Polling: PollingConfig{Interval: "invalid"},
			},
			wantErr: true,
			errMsg:  "invalid polling interval",
		},
		{
			name: "invalid encryption key length",
			cfg: Config{
				Server:   ServerConfig{Port: 8080},
				Polling:  PollingConfig{Interval: "5m"},
				Security: SecurityConfig{EncryptionKey: "too-short"},
			},
			wantErr: true,
			errMsg:  "encryption_key must be exactly 32 bytes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != nil && !strings.Contains(err.Error(), tt.errMsg) {
				t.Errorf("Validate() error = %v, want error containing %q", err, tt.errMsg)
			}
		})
	}
}

func TestLoad_ValidationFailsForInvalidConfig(t *testing.T) {
	// Test that Load() returns validation errors
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "envision.yaml")

	yamlContent := `
server:
  port: 99999

polling:
  interval: "5m"
`
	if err := os.WriteFile(configPath, []byte(yamlContent), 0644); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}

	_, err := Load(configPath)
	if err == nil {
		t.Error("Load() expected validation error for invalid port, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("Load() error = %v, want error containing 'validation failed'", err)
	}
}
