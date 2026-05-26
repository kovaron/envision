package models

import "time"

// User represents a user in the system
type User struct {
	ID           int64      `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"` // Never expose in JSON
	Email        *string    `json:"email,omitempty"`
	Role         string     `json:"role"` // admin, editor, viewer
	CreatedAt    *time.Time `json:"created_at,omitempty"`
}

// Session represents a user session
type Session struct {
	ID        string     `json:"id"`
	UserID    int64      `json:"user_id"`
	ExpiresAt time.Time  `json:"expires_at"`
	CreatedAt *time.Time `json:"created_at,omitempty"`
}

// Role constants
const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// IsAdmin returns true if the user has admin role
func (u *User) IsAdmin() bool {
	return u != nil && u.Role == RoleAdmin
}

// Repository represents a GitHub repository being tracked
type Repository struct {
	ID            int64      `json:"id"`
	RepoOwner     string     `json:"repo_owner"`
	RepoName      string     `json:"repo_name"`
	Provider      string     `json:"provider"`                  // "github" or "gitlab"
	LastFetchedAt *time.Time `json:"last_fetched_at,omitempty"` // when data was last fetched from provider
	LastSyncedAt  *time.Time `json:"last_synced_at,omitempty"`
	CreatedAt     *time.Time `json:"created_at,omitempty"`
}

// Environment represents a deployment environment (Dev, Staging, Prod)
type Environment struct {
	ID           int64  `json:"id"`
	RepositoryID int64  `json:"repository_id"`
	Name         string `json:"name"`
	DisplayOrder int    `json:"display_order"`
	AuthType     string `json:"auth_type"` // "none", "bearer", "basic"
	AuthUser     string `json:"auth_user"` // username for basic auth
	AuthPass     string `json:"-"`         // password/token (not in JSON)
}

// App represents an application within a repository
type App struct {
	ID           int64
	RepositoryID int64
	Name         string
	CreatedAt    time.Time
}

// AppEnvironment links an app to an environment with version URL
type AppEnvironment struct {
	ID            int64
	AppID         int64
	EnvironmentID int64
	VersionURL    string
	JSONPath      string
}

// DeploymentEvent records when a SHA was detected in an environment
type DeploymentEvent struct {
	ID               int64
	AppEnvironmentID int64
	SHA              string
	DetectedAt       time.Time
	DetectionMethod  string // "poll", "manual", "webhook"
}

// Commit represents a cached GitHub commit
type Commit struct {
	ID              int64      `json:"id"`
	RepoID          int64      `json:"repo_id"`
	SHA             string     `json:"sha"`
	Message         string     `json:"message"`
	AuthorName      string     `json:"author_name"`
	AuthorLogin     string     `json:"author_login,omitempty"`
	AuthorAvatarURL string     `json:"author_avatar_url,omitempty"`
	AuthorDate      time.Time  `json:"author_date"`
	HTMLURL         string     `json:"html_url,omitempty"`
	FetchedAt       *time.Time `json:"fetched_at,omitempty"`
}

// Tag represents a git tag (lightweight or annotated)
type Tag struct {
	ID         int64      `json:"id"`
	RepoID     int64      `json:"repo_id"`
	Name       string     `json:"name"`
	SHA        string     `json:"sha"`
	TagType    string     `json:"tag_type"` // "lightweight" or "annotated"
	TaggerName string     `json:"tagger_name,omitempty"`
	TaggerDate *time.Time `json:"tagger_date,omitempty"`
	HTMLURL    string     `json:"html_url,omitempty"`
}

// IssuePattern represents a pattern to extract issue keys from commit messages
type IssuePattern struct {
	ID           int64      `json:"id"`
	RepoID       int64      `json:"repo_id"`
	Name         string     `json:"name"`          // "JIRA", "GitHub Issues", etc.
	RegexPattern string     `json:"regex_pattern"` // `([A-Z]+-\d+)` for JIRA
	BaseURL      string     `json:"base_url"`      // "https://company.atlassian.net/browse/"
	CreatedAt    *time.Time `json:"created_at,omitempty"`
}

// CommitIssue represents an issue extracted from a commit message
type CommitIssue struct {
	ID       int64  `json:"id"`
	CommitID int64  `json:"commit_id"`
	IssueKey string `json:"issue_key"`
	IssueURL string `json:"issue_url"`
}

// Integration represents a provider configuration (GitHub, GitLab, etc.)
type Integration struct {
	ID             int64      `json:"id"`
	ProviderType   string     `json:"provider_type"` // "github", "gitlab", "jira"
	Name           string     `json:"name"`          // Display name
	BaseURL        string     `json:"base_url"`      // API base URL (optional, for self-hosted)
	EncryptedToken string     `json:"-"`             // AES-GCM encrypted token
	IsActive       bool       `json:"is_active"`
	CreatedAt      *time.Time `json:"created_at,omitempty"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty"`
}

// Provider type constants
const (
	ProviderGitHub = "github"
	ProviderGitLab = "gitlab"
	ProviderJira   = "jira"
)
