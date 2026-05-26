package providers

import (
	"testing"
	"time"

	"go-github-tracker/internal/models"
)

// mockProvider is a mock implementation of GitProvider for testing
type mockProvider struct {
	name        string
	displayName string
}

func newMockProvider(name, displayName string) *mockProvider {
	return &mockProvider{
		name:        name,
		displayName: displayName,
	}
}

func (m *mockProvider) GetName() string {
	return m.name
}

func (m *mockProvider) GetDisplayName() string {
	return m.displayName
}

func (m *mockProvider) FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error) {
	return nil, nil
}

func (m *mockProvider) FetchTags(owner, repo string) ([]*models.Tag, error) {
	return nil, nil
}

func (m *mockProvider) GetCommitURL(owner, repo, sha string) string {
	return ""
}

func (m *mockProvider) GetTagURL(owner, repo, tag string) string {
	return ""
}

func TestProviderManagerRegister(t *testing.T) {
	pm := NewProviderManager()
	mock := newMockProvider("github", "GitHub")

	pm.Register(mock)

	if pm.Get("github") == nil {
		t.Error("Expected provider to be registered")
	}

	retrieved := pm.Get("github")
	if retrieved.GetName() != "github" {
		t.Errorf("Expected provider name 'github', got '%s'", retrieved.GetName())
	}
	if retrieved.GetDisplayName() != "GitHub" {
		t.Errorf("Expected display name 'GitHub', got '%s'", retrieved.GetDisplayName())
	}
}

func TestProviderManagerGet(t *testing.T) {
	pm := NewProviderManager()
	mock1 := newMockProvider("github", "GitHub")
	mock2 := newMockProvider("gitlab", "GitLab")

	pm.Register(mock1)
	pm.Register(mock2)

	// Test getting existing providers
	if pm.Get("github") == nil {
		t.Error("Expected to get 'github' provider")
	}
	if pm.Get("gitlab") == nil {
		t.Error("Expected to get 'gitlab' provider")
	}

	// Test getting non-existent provider
	if pm.Get("bitbucket") != nil {
		t.Error("Expected nil for non-existent provider")
	}
}

func TestProviderManagerList(t *testing.T) {
	pm := NewProviderManager()

	// Test empty list
	if len(pm.List()) != 0 {
		t.Error("Expected empty list for new manager")
	}

	// Add providers
	mock1 := newMockProvider("github", "GitHub")
	mock2 := newMockProvider("gitlab", "GitLab")
	mock3 := newMockProvider("bitbucket", "Bitbucket")

	pm.Register(mock1)
	pm.Register(mock2)
	pm.Register(mock3)

	// Test list
	providers := pm.List()
	if len(providers) != 3 {
		t.Errorf("Expected 3 providers, got %d", len(providers))
	}

	// Verify all providers are in the list
	names := make(map[string]bool)
	for _, p := range providers {
		names[p.GetName()] = true
	}

	if !names["github"] {
		t.Error("Expected 'github' in provider list")
	}
	if !names["gitlab"] {
		t.Error("Expected 'gitlab' in provider list")
	}
	if !names["bitbucket"] {
		t.Error("Expected 'bitbucket' in provider list")
	}
}

func TestProviderManagerAvailable(t *testing.T) {
	pm := NewProviderManager()

	// Test empty list
	if len(pm.Available()) != 0 {
		t.Error("Expected empty list for new manager")
	}

	// Add providers
	mock1 := newMockProvider("github", "GitHub")
	mock2 := newMockProvider("gitlab", "GitLab")

	pm.Register(mock1)
	pm.Register(mock2)

	// Test available names
	names := pm.Available()
	if len(names) != 2 {
		t.Errorf("Expected 2 provider names, got %d", len(names))
	}

	// Convert to map for easier checking
	nameMap := make(map[string]bool)
	for _, name := range names {
		nameMap[name] = true
	}

	if !nameMap["github"] {
		t.Error("Expected 'github' in available names")
	}
	if !nameMap["gitlab"] {
		t.Error("Expected 'gitlab' in available names")
	}
}
