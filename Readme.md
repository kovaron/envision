# Envision

![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)
![Coverage](https://img.shields.io/badge/coverage-75%25-green)
![Tests](https://img.shields.io/badge/tests-173%20passing-brightgreen)
![License](https://img.shields.io/badge/license-MIT-blue)

A Go web application that tracks deployment status across multiple environments and applications. Answer the question: **"Which version is running in which environment?"**

## Features

- **Multi-App Support**: Track multiple applications within a single repository
- **Environment Matrix**: Visual grid showing deployment status across all apps and environments
- **Deployment Timeline**: Historical record of all deployments with timestamps
- **Three Detection Methods**:
  - Manual refresh via UI button
  - Automatic background polling (configurable interval)
  - GitHub webhook integration for instant updates
- **JSONPath Extraction**: Flexible SHA extraction from any JSON endpoint
- **Persistent Storage**: SQLite database for configuration and history
- **User Management**: Role-based access control (admin, editor, viewer)
- **Git Providers**: Support for GitHub and GitLab (including self-hosted)
- **Issue Tracking**: Automatic extraction of JIRA, GitHub, and Linear issue references from commits
- **Commit History**: Paginated view of commits with tag associations

## Quick Start

```bash
# Clone and build
git clone https://github.com/your-org/envision.git
cd envision
go build .

# Run (with optional config)
export GITHUB_TOKEN="your_token"  # For GitHub API (optional)
export POLL_INTERVAL="5m"         # Polling interval (default: 5m)
export PORT="8080"                # HTTP port (default: 8080)

./envision
```

Open http://localhost:8080 in your browser.

**Default credentials:** `admin` / `admin`

For development without authentication:
```bash
AUTH_ENABLED=false ./envision
```

## Docker

The recommended way to run Envision in production:

```bash
# Quick start with Docker Compose
curl -O https://raw.githubusercontent.com/your-org/envision/main/docker-compose.yaml
export ENCRYPTION_KEY="your-32-character-secret-key!!"
export ADMIN_PASSWORD_HASH='$2a$12$...'  # bcrypt hash
docker compose up -d
```

Or run directly with Docker:

```bash
docker run -d \
  -p 8080:8080 \
  -v envision-data:/app/data \
  -e ENCRYPTION_KEY="your-32-character-secret-key!!" \
  -e ADMIN_PASSWORD_HASH='$2a$12$...' \
  ghcr.io/your-org/envision:latest
```

**Note:** Docker is the recommended deployment method. Pre-built binaries are available for Linux (amd64, arm64) on the [Releases](https://github.com/your-org/envision/releases) page.

## Usage

### 1. Add a Repository

Enter the GitHub owner and repository name (e.g., `golang/go`).

### 2. Configure Environments

Add your deployment environments (Dev, Staging, Production, etc.).

### 3. Add Applications

For each app, configure:
- **Version URL**: HTTP endpoint that returns JSON with the deployed version
- **JSONPath**: Expression to extract the SHA (e.g., `$.git.sha`, `$.version.commit`)

### 4. View Deployments

The matrix view shows which version is deployed where. Click "Refresh Now" to check all endpoints.

## GitHub Webhook

Configure GitHub to send `deployment_status` webhooks to:

```
POST /webhook/github
```

Environment naming convention: `{app}-{environment}` (e.g., `frontend-production`)

## Architecture

```
.
├── main.go                 # Application entry point
├── internal/
│   ├── auth/               # Authentication (sessions, middleware, passwords)
│   ├── crypto/             # Password hashing utilities
│   ├── db/                 # Database layer (SQLite)
│   ├── handlers/           # HTTP handlers
│   ├── integration/        # Integration tests
│   ├── issues/             # Issue pattern matching (JIRA, GitHub, Linear)
│   ├── models/             # Data structures
│   ├── providers/          # Git providers (GitHub, GitLab)
│   └── services/           # Business logic (poller, fetchers)
└── templates/              # HTML templates
```

## Testing

```bash
# Run all tests
go test ./... -v

# With coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Coverage

Coverage by package (as of 2026-02-20):

| Package | Coverage | Notes |
|---------|----------|-------|
| `internal/auth` | 86.7% | Authentication, sessions, middleware |
| `internal/db` | 64.7% | Database operations |
| `internal/handlers` | 67.6% | HTTP handlers |
| `internal/issues` | 90.6% | Issue pattern matching |
| `internal/services` | 85.0% | Business logic (poller, fetchers) |
| `internal/providers` | 30.7% | External API calls (see below) |

**Excluded from coverage metrics:**

| Package/File | Reason |
|--------------|--------|
| `main.go` | Application entry point and wiring |
| `internal/models/` | Pure data structures, no logic |
| `internal/crypto/` | Password utilities (duplicate of auth, created to break import cycle) |
| `internal/integration/` | Integration test files |

**Low coverage explanation:**

- `internal/providers` (30.7%): The `FetchCommits` and `FetchTags` methods require real GitHub/GitLab API calls. URL generation and interface compliance are fully tested.

## Configuration

Envision can be configured via environment variables or a `config.yaml` file.

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | HTTP server port |
| `BASE_URL` | `http://localhost:8080` | Public URL (for OAuth callbacks) |
| `POLL_INTERVAL` | `5m` | Background polling interval |
| `AUTH_ENABLED` | `true` | Set to `false` to disable authentication |
| `ENCRYPTION_KEY` | - | 32-character key for AES-256 token encryption |
| `ADMIN_PASSWORD_HASH` | - | Bcrypt hash for default admin password |
| `GITHUB_TOKEN` | - | GitHub API token ([scopes](#provider-tokens)) |
| `GITLAB_TOKEN` | - | GitLab API token ([scopes](#provider-tokens)) |
| `GITLAB_URL` | `gitlab.com` | GitLab instance URL (for self-hosted) |

### Provider Tokens

Envision needs read access to fetch commits and tags from your repositories.

**GitHub** ([create token](https://github.com/settings/tokens)):

| Scope | When Required |
|-------|---------------|
| `public_repo` | Public repositories only |
| `repo` | Private repositories (includes public) |

**GitLab** ([create token](https://gitlab.com/-/profile/personal_access_tokens)):

| Scope | Purpose |
|-------|---------|
| `read_api` | Access repository metadata |
| `read_repository` | Fetch commits and tags |

**Issue Tracking (JIRA, GitHub Issues, Linear):**

No API token required. Envision extracts issue keys from commit messages using regex patterns and generates links to your issue tracker. Configure patterns in repository settings.
| `GOOGLE_CLIENT_ID` | - | Google OAuth client ID |
| `GOOGLE_CLIENT_SECRET` | - | Google OAuth client secret |

### Configuration File

Create a `config.yaml` in the working directory:

```yaml
server:
  port: 8080
  base_url: http://localhost:8080

auth:
  enabled: true
  admin_password_hash: "$2a$12$..."  # bcrypt hash

polling:
  interval: 5m

providers:
  github:
    token: ghp_...
  gitlab:
    token: glpat-...
    url: https://gitlab.example.com

google_oauth:
  client_id: "..."
  client_secret: "..."

encryption:
  key: "your-32-character-secret-key!!"
```

## Database Schema

The application uses SQLite with the following tables:

**Core:**
- `repositories` - Tracked repositories
- `environments` - Deployment environments per repository
- `apps` - Applications within repositories
- `app_environments` - Version URL config per app/environment
- `deployment_events` - Deployment history with timestamps

**Git Data:**
- `commits` - Cached commit information
- `tags` - Git tags with SHA references
- `issue_patterns` - Regex patterns for issue matching (JIRA, GitHub, Linear)
- `commit_issues` - Links between commits and matched issues

**Authentication:**
- `users` - User accounts with roles (admin, editor, viewer)
- `sessions` - Authentication sessions

## API Routes

| Route | Method | Description |
|-------|--------|-------------|
| `/` | GET | List repositories |
| `/` | POST | Create repository |
| `/repo/{id}` | GET | View deployment matrix |
| `/repo/{id}` | POST | Trigger manual refresh |
| `/repo/{id}/settings` | GET/POST | Configure apps & environments |
| `/repo/{id}/delete` | POST | Delete repository |
| `/repo/{id}/app/{appId}/delete` | POST | Delete app |
| `/webhook/github` | POST | GitHub deployment webhook |

## License

MIT
