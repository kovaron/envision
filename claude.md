# Envision

## Project Overview

A Go web application that tracks GitHub/GitLab repository commits and visualizes their deployment status across different environments (Dev, Staging, Production). It answers: **"Which version is currently running in which environment?"**

## Tech Stack

| Layer | Technology |
|-------|------------|
| Backend | Go 1.22 |
| Frontend | HTML5, CSS3, Vanilla JS |
| Database | SQLite (`config.db`) |
| Git Providers | GitHub (`go-github/v72`), GitLab (`go-gitlab`) |
| Auth | bcrypt + session-based |
| Encryption | AES-256-GCM for token storage |
| JSON Parsing | `ojg/jp` (JSONPath) |

### Key Dependencies

- `github.com/google/go-github/v72` - GitHub API client
- `github.com/xanzy/go-gitlab` - GitLab API client
- `golang.org/x/oauth2` - OAuth2 authentication
- `golang.org/x/crypto/bcrypt` - Password hashing
- `github.com/ohler55/ojg/jp` - JSONPath extraction
- `github.com/mattn/go-sqlite3` - SQLite driver

## Project Structure

```
.
├── main.go                           # Application entry point, HTTP server setup
├── go.mod / go.sum                   # Module definition
├── config.db                         # SQLite database (runtime)
├── internal/
│   ├── auth/                         # Authentication system
│   │   ├── handlers.go               # Login/logout handlers
│   │   ├── middleware.go             # Session loading middleware
│   │   ├── session.go                # Session management
│   │   └── password.go               # bcrypt password hashing
│   ├── crypto/
│   │   ├── token.go                  # AES-GCM token encryption
│   │   └── password.go               # Password utilities
│   ├── db/                           # Database layer
│   │   ├── db.go                     # DB wrapper, migrations
│   │   ├── users.go                  # User CRUD
│   │   ├── sessions.go               # Session CRUD
│   │   ├── repositories.go           # Repository CRUD
│   │   ├── environments.go           # Environment CRUD
│   │   ├── apps.go                   # App CRUD
│   │   ├── app_environments.go       # App-Environment links
│   │   ├── commits.go                # Commit caching
│   │   ├── tags.go                   # Tag caching
│   │   ├── deployment_events.go      # Deployment event tracking
│   │   ├── issue_patterns.go         # Issue pattern CRUD
│   │   └── integrations.go           # Provider integration CRUD
│   ├── handlers/                     # HTTP handlers
│   │   ├── handlers.go               # Base handler struct
│   │   ├── repository_handlers.go    # Repository views/CRUD
│   │   ├── org_handlers.go           # User settings
│   │   ├── integration_handlers.go   # Provider integrations
│   │   └── webhook_handler.go        # GitHub webhook support
│   ├── issues/
│   │   └── matcher.go                # Issue key extraction from commits
│   ├── models/
│   │   └── models.go                 # All domain structs
│   ├── providers/                    # Git provider abstraction
│   │   ├── provider.go               # Provider interface + manager
│   │   ├── github.go                 # GitHub implementation
│   │   └── gitlab.go                 # GitLab implementation
│   ├── services/                     # Business logic
│   │   ├── commit_fetcher.go         # Fetch commits from providers
│   │   ├── tag_fetcher.go            # Fetch tags from providers
│   │   ├── version_fetcher.go        # Fetch version from endpoints
│   │   ├── deployment_detector.go    # Detect deployments
│   │   ├── poller.go                 # Background polling service
│   │   └── github_syncer.go          # GitHub data sync
│   └── integration/
│       └── integration_test.go       # Integration tests
└── templates/                        # HTML templates
    ├── index.html                    # Dashboard/repository list
    ├── repository_view.html          # Repository detail view
    ├── commits.html                  # Commit browser
    ├── settings.html                 # Repository settings
    ├── login.html                    # Login page
    ├── org_settings.html             # User settings
    └── integrations.html             # Provider integrations settings
```

## Key Features

1. **Authentication & Authorization** - Session-based auth with roles (admin/editor/viewer)
2. **Google OAuth Integration** - Sign in with Google (auto-creates viewer accounts)
3. **Multi-Provider Support** - GitHub and GitLab via unified Provider interface
4. **Repository Tracking** - Track commits and tags from configured repos
5. **Apps per Repository** - Multiple apps within a single repo (monorepo support)
6. **Environment Tracking** - Configure version endpoints per app/environment
7. **Deployment Detection** - Poll endpoints and detect SHA changes
8. **Issue Linking** - Extract issue keys from commits via regex patterns (JIRA, GitHub Issues)
9. **Background Polling** - Automatic deployment detection at configurable intervals
10. **Webhook Support** - GitHub webhooks for real-time updates
11. **Token Encryption** - AES-256-GCM encryption for stored API tokens
12. **Authenticated Endpoints** - Support for Bearer/Basic auth on version endpoints

## Architecture

### Data Flow

```
Browser (HTML/JS)
       │ HTTP GET/POST
       ▼
Go HTTP Server (:8080)
       │
   ┌───┴───┬───────────┬─────────────┐
   ▼       ▼           ▼             ▼
SQLite   Provider    Environment   Webhooks
  DB     Manager     Endpoints     (GitHub)
         │           (JSON+JSONPath)
    ┌────┴────┐
    ▼         ▼
 GitHub    GitLab
  API       API
```

### Core Components

| Component | Purpose |
|-----------|---------|
| `ProviderManager` | Registry of configured git providers |
| `CommitFetcher` | Fetches and caches commits from providers |
| `TagFetcher` | Fetches and caches tags from providers |
| `VersionFetcher` | Queries environment endpoints for current SHA |
| `DeploymentDetector` | Correlates commits with detected SHAs |
| `Poller` | Background service for periodic deployment checks |
| `IssueMatcher` | Extracts issue keys from commit messages |
| `SessionManager` | Handles user sessions and authentication |
| `TokenEncryptor` | AES-GCM encryption for API tokens |
| `GoogleAuthHandler` | Google OAuth authentication |

### Google OAuth Integration

Users can sign in with Google. When a user authenticates via Google:

1. If user email already exists in the database, user is authenticated
2. If no matching user, a new viewer account is automatically created
3. Admins can promote users to higher roles via the Settings page

## Data Models

### Core Entities (internal/models/models.go)

| Model | Purpose |
|-------|---------|
| `User` | User account (username, password_hash, role) |
| `Session` | User session (id, user_id, expires_at) |
| `Repository` | Tracked repository (owner, name, provider) |
| `Environment` | Deployment environment (name, auth settings) |
| `App` | Application within a repository |
| `AppEnvironment` | Links app to environment (version_url, json_path) |
| `DeploymentEvent` | Detected deployment (sha, detected_at, method) |
| `Commit` | Cached commit (sha, message, author, date) |
| `Tag` | Cached tag (name, sha, type) |
| `IssuePattern` | Issue extraction config (regex, base_url) |
| `Integration` | Provider config (encrypted_token, base_url) |

### Roles

- `admin` - Full access, can manage users and integrations
- `editor` - Can create/edit repositories and environments
- `viewer` - Read-only access

## Database Schema

Key tables (see `internal/db/db.go` for full schema):

- `users` - User accounts with bcrypt passwords
- `sessions` - Active sessions
- `repositories` - Tracked repos with provider type
- `environments` - Named environments with optional auth
- `apps` - Applications within repos
- `app_environments` - Version URL + JSONPath per app/env
- `deployment_events` - Detected deployments with timestamps
- `commits` - Cached commits
- `tags` - Cached tags
- `issue_patterns` - Regex patterns for issue extraction
- `commit_issues` - Extracted issue references
- `integrations` - Provider configs (encrypted tokens)

## Setup & Running

```bash
# Required for token encryption (32-byte key)
export ENCRYPTION_KEY="your-32-character-secret-key!!"

# Optional: Provider tokens (fallback if no DB integrations)
export GITHUB_TOKEN="ghp_..."
export GITLAB_TOKEN="glpat-..."
export GITLAB_URL="https://gitlab.example.com"  # For self-hosted

# Optional configuration
export AUTH_ENABLED=true        # Enable authentication (default: true)
export POLL_INTERVAL=5m         # Background polling interval
export PORT=8080                # HTTP port

# Install dependencies
go mod download

# Run
go run main.go

# Access at http://localhost:8080/
# Default admin login: admin / admin
```

## Environment Variables

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `ENCRYPTION_KEY` | For integrations | - | 32-byte key for AES-256 token encryption |
| `GITHUB_TOKEN` | No | - | GitHub PAT (fallback if no DB integration) |
| `GITLAB_TOKEN` | No | - | GitLab PAT (fallback if no DB integration) |
| `GITLAB_URL` | No | gitlab.com | GitLab instance URL |
| `GOOGLE_CLIENT_ID` | No | - | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | No | - | Google OAuth client secret |
| `BASE_URL` | No | http://localhost:8080 | Base URL for OAuth callbacks |
| `AUTH_ENABLED` | No | true | Enable/disable authentication |
| `POLL_INTERVAL` | No | 5m | Background polling interval |
| `PORT` | No | 8080 | HTTP server port |

## API Routes

| Route | Method | Auth | Description |
|-------|--------|------|-------------|
| `/` | GET | Required | Dashboard with repository list |
| `/login` | GET/POST | Public | Login page and authentication |
| `/logout` | GET | Required | Logout and clear session |
| `/auth/google` | GET | Public | Google OAuth redirect |
| `/auth/google/callback` | GET | Public | Google OAuth callback |
| `/repo/{owner}/{name}` | GET | Required | Repository detail view |
| `/repo/{owner}/{name}` | POST | Required | Refresh repository data |
| `/repo/{owner}/{name}/commits` | GET | Required | Commit browser |
| `/repo/{owner}/{name}/settings` | GET/POST | Required | Repository settings |
| `/repo/{owner}/{name}/delete` | POST | Required | Delete repository |
| `/repo/{owner}/{name}/app/{id}/delete` | POST | Required | Delete app |
| `/repo/{owner}/{name}/patterns/{id}/delete` | POST | Required | Delete issue pattern |
| `/settings` | GET/POST | Admin | User management |
| `/settings/users` | POST | Admin | Create user |
| `/settings/users/{id}` | DELETE | Admin | Delete user |
| `/settings/integrations` | GET/POST | Admin | Provider integrations |
| `/settings/integrations/{id}` | POST | Admin | Update integration |
| `/settings/integrations/{id}/delete` | POST | Admin | Delete integration |
| `/webhook/github` | POST | Public | GitHub webhook receiver |

## Testing

```bash
# Run all tests
go test ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Development Notes

### Adding a New Provider

1. Implement the `Provider` interface in `internal/providers/`
2. Add provider type constant to `internal/models/models.go`
3. Update `ProviderManager.LoadFromIntegration()` in `provider.go`
4. Add UI options in `integrations.html`

### Security Considerations

- API tokens are encrypted with AES-256-GCM before storage
- Passwords are hashed with bcrypt (cost 12)
- Session tokens are cryptographically random
- Environment endpoint auth credentials are stored separately

### Completed Improvements (vs original)

- [x] Authentication/authorization layer
- [x] Multi-provider support (GitHub, GitLab)
- [x] Background auto-polling for live updates
- [x] Webhook support for real-time updates
- [x] Test coverage
- [x] Clean package structure

### Remaining Improvements

- [ ] Support branch selection (currently uses default branch)
- [ ] Internationalization (currently Hungarian-only in places)
- [ ] Docker containerization
- [ ] Configuration via YAML/JSON file
- [ ] OAuth2 login for providers
