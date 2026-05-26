package providers

import (
	"fmt"
	"log"
	"time"

	"go-github-tracker/internal/models"
)

// Provider defines the interface for Git hosting providers (GitHub, GitLab, etc.)
type Provider interface {
	// GetName returns the provider identifier (e.g., "github", "gitlab")
	GetName() string

	// GetDisplayName returns the human-readable provider name (e.g., "GitHub", "GitLab")
	GetDisplayName() string

	// FetchCommits retrieves commits from the provider
	// If since is nil, fetches all commits
	FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error)

	// FetchTags retrieves tags from the provider
	FetchTags(owner, repo string) ([]*models.Tag, error)

	// GetCommitURL returns the URL to view a specific commit
	GetCommitURL(owner, repo, sha string) string

	// GetTagURL returns the URL to view a specific tag
	GetTagURL(owner, repo, tag string) string
}

// ProviderManager manages a registry of available providers
type ProviderManager struct {
	providers map[string]Provider
}

// NewProviderManager creates a new ProviderManager
func NewProviderManager() *ProviderManager {
	return &ProviderManager{
		providers: make(map[string]Provider),
	}
}

// Register adds a provider to the registry
func (pm *ProviderManager) Register(provider Provider) {
	pm.providers[provider.GetName()] = provider
}

// Get retrieves a provider by name
func (pm *ProviderManager) Get(name string) Provider {
	return pm.providers[name]
}

// List returns all registered providers
func (pm *ProviderManager) List() []Provider {
	result := make([]Provider, 0, len(pm.providers))
	for _, p := range pm.providers {
		result = append(result, p)
	}
	return result
}

// Available returns a list of available provider names
func (pm *ProviderManager) Available() []string {
	result := make([]string, 0, len(pm.providers))
	for name := range pm.providers {
		result = append(result, name)
	}
	return result
}

// Clear removes all registered providers
func (pm *ProviderManager) Clear() {
	pm.providers = make(map[string]Provider)
}

// LoadFromIntegration creates and registers a provider from an integration
func (pm *ProviderManager) LoadFromIntegration(providerType, token, baseURL string) error {
	switch providerType {
	case models.ProviderGitHub:
		provider := NewGitHub(token)
		pm.Register(provider)
		log.Printf("Loaded GitHub provider")
		return nil

	case models.ProviderGitLab:
		provider, err := NewGitLab(token, baseURL)
		if err != nil {
			return fmt.Errorf("failed to create GitLab provider: %w", err)
		}
		pm.Register(provider)
		log.Printf("Loaded GitLab provider (base: %s)", baseURL)
		return nil

	default:
		return fmt.Errorf("unknown provider type: %s", providerType)
	}
}
