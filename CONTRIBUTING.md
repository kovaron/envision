# Contributing to Envision

Thank you for your interest in contributing to Envision! This document provides guidelines and instructions for contributing.

## Development Setup

### Prerequisites

- Go 1.24 or later
- SQLite3
- Git

### Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/your-org/envision.git
   cd envision
   ```

3. Install dependencies:
   ```bash
   go mod download
   ```

4. Run tests to verify setup:
   ```bash
   go test ./...
   ```

5. Start the development server:
   ```bash
   AUTH_ENABLED=false go run main.go
   ```

## Making Changes

### Code Style

- Follow standard Go conventions and idioms
- Use `gofmt` to format your code
- Run `go vet` to catch common issues
- Write tests for new functionality

### Testing

All contributions should include appropriate tests:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Run tests for a specific package
go test ./internal/handlers/...
```

### Commit Messages

Use clear, descriptive commit messages:
- `feat:` for new features
- `fix:` for bug fixes
- `docs:` for documentation changes
- `refactor:` for code refactoring
- `test:` for adding or updating tests

Example: `feat: add deployment history export`

## Pull Request Process

1. Create a feature branch from `main`:
   ```bash
   git checkout -b feature/my-feature
   ```

2. Make your changes and commit them

3. Ensure all tests pass:
   ```bash
   go test ./...
   ```

4. Push to your fork and create a Pull Request

5. Wait for review - maintainers will provide feedback

## Project Structure

```
.
├── main.go                 # Application entry point
├── internal/
│   ├── auth/               # Authentication system
│   ├── config/             # Configuration loading
│   ├── crypto/             # Encryption utilities
│   ├── db/                 # Database layer (SQLite)
│   ├── handlers/           # HTTP request handlers
│   ├── integration/        # Integration tests
│   ├── issues/             # Issue pattern matching
│   ├── models/             # Data structures
│   ├── providers/          # Git provider integrations
│   └── services/           # Business logic
└── templates/              # HTML templates
```

## Reporting Issues

When reporting bugs, please include:
- Go version (`go version`)
- Operating system
- Steps to reproduce
- Expected vs actual behavior

## Releasing (Maintainers)

Releases are automated via GitHub Actions when a version tag is pushed.

### Required GitHub Secrets

Configure these in Settings > Secrets and variables > Actions:

| Secret | Description |
|--------|-------------|
| `DOCKERHUB_USERNAME` | Docker Hub username for image publishing |
| `DOCKERHUB_TOKEN` | Docker Hub access token (not password) |

Note: `GITHUB_TOKEN` is automatically provided and used for GitHub Container Registry.

### Creating a Release

```bash
# Ensure all tests pass
go test ./...

# Tag the release
git tag v1.0.0
git push origin v1.0.0
```

The release workflow will:
1. Run tests
2. Build Linux binaries (amd64, arm64)
3. Build and push Docker images to Docker Hub and GHCR
4. Create a GitHub Release with binaries and checksums

## Questions?

Feel free to open an issue for any questions about contributing.
