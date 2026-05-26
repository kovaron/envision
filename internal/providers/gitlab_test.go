package providers

import (
	"testing"
)

func TestGitLabProviderName(t *testing.T) {
	// Create a GitLab provider with a nil client (we won't call API methods)
	provider := NewGitLabWithClient(nil, "https://gitlab.example.com")

	if provider.GetName() != "gitlab" {
		t.Errorf("Expected name 'gitlab', got '%s'", provider.GetName())
	}

	if provider.GetDisplayName() != "GitLab" {
		t.Errorf("Expected display name 'GitLab', got '%s'", provider.GetDisplayName())
	}
}

func TestGitLabProviderGetCommitURL(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		owner    string
		repo     string
		sha      string
		expected string
	}{
		{
			name:     "default gitlab.com",
			baseURL:  "",
			owner:    "myorg",
			repo:     "myrepo",
			sha:      "abc123",
			expected: "https://gitlab.com/myorg/myrepo/-/commit/abc123",
		},
		{
			name:     "custom gitlab instance",
			baseURL:  "https://gitlab.example.com",
			owner:    "testorg",
			repo:     "testrepo",
			sha:      "def456",
			expected: "https://gitlab.example.com/testorg/testrepo/-/commit/def456",
		},
		{
			name:     "with long SHA",
			baseURL:  "https://gitlab.com",
			owner:    "user",
			repo:     "project",
			sha:      "1234567890abcdef1234567890abcdef12345678",
			expected: "https://gitlab.com/user/project/-/commit/1234567890abcdef1234567890abcdef12345678",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := NewGitLabWithClient(nil, tt.baseURL)
			url := provider.GetCommitURL(tt.owner, tt.repo, tt.sha)
			if url != tt.expected {
				t.Errorf("Expected URL '%s', got '%s'", tt.expected, url)
			}
		})
	}
}

func TestGitLabProviderGetTagURL(t *testing.T) {
	tests := []struct {
		name     string
		baseURL  string
		owner    string
		repo     string
		tag      string
		expected string
	}{
		{
			name:     "default gitlab.com",
			baseURL:  "",
			owner:    "myorg",
			repo:     "myrepo",
			tag:      "v1.0.0",
			expected: "https://gitlab.com/myorg/myrepo/-/tags/v1.0.0",
		},
		{
			name:     "custom gitlab instance",
			baseURL:  "https://gitlab.example.com",
			owner:    "testorg",
			repo:     "testrepo",
			tag:      "v2.0.0",
			expected: "https://gitlab.example.com/testorg/testrepo/-/tags/v2.0.0",
		},
		{
			name:     "tag without v prefix",
			baseURL:  "https://gitlab.com",
			owner:    "user",
			repo:     "project",
			tag:      "1.0.0",
			expected: "https://gitlab.com/user/project/-/tags/1.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := NewGitLabWithClient(nil, tt.baseURL)
			url := provider.GetTagURL(tt.owner, tt.repo, tt.tag)
			if url != tt.expected {
				t.Errorf("Expected URL '%s', got '%s'", tt.expected, url)
			}
		})
	}
}

func TestGitLabProviderImplementsInterface(t *testing.T) {
	var _ Provider = (*GitLabProvider)(nil)

	// Also test that a created instance implements the interface
	provider := NewGitLabWithClient(nil, "https://gitlab.com")
	var _ Provider = provider

	// Verify all interface methods are callable
	name := provider.GetName()
	if name != "gitlab" {
		t.Errorf("Expected name 'gitlab', got '%s'", name)
	}

	displayName := provider.GetDisplayName()
	if displayName != "GitLab" {
		t.Errorf("Expected display name 'GitLab', got '%s'", displayName)
	}

	// Test URL methods work
	commitURL := provider.GetCommitURL("owner", "repo", "sha")
	if commitURL == "" {
		t.Error("GetCommitURL returned empty string")
	}

	tagURL := provider.GetTagURL("owner", "repo", "tag")
	if tagURL == "" {
		t.Error("GetTagURL returned empty string")
	}

	// Note: FetchCommits and FetchTags cannot be tested without a real client
	// The methods exist and implement the GitProvider interface
}
