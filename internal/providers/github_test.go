package providers

import (
	"testing"

	"github.com/google/go-github/v60/github"
)

func TestGitHubProviderName(t *testing.T) {
	provider := NewGitHubWithClient(github.NewClient(nil))

	if got := provider.GetName(); got != "github" {
		t.Errorf("GetName() = %q, want %q", got, "github")
	}

	if got := provider.GetDisplayName(); got != "GitHub" {
		t.Errorf("GetDisplayName() = %q, want %q", got, "GitHub")
	}
}

func TestGitHubProviderGetCommitURL(t *testing.T) {
	provider := NewGitHubWithClient(github.NewClient(nil))

	tests := []struct {
		name  string
		owner string
		repo  string
		sha   string
		want  string
	}{
		{
			name:  "basic URL",
			owner: "facebook",
			repo:  "react",
			sha:   "abc123",
			want:  "https://github.com/facebook/react/commit/abc123",
		},
		{
			name:  "different owner",
			owner: "golang",
			repo:  "go",
			sha:   "def456",
			want:  "https://github.com/golang/go/commit/def456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := provider.GetCommitURL(tt.owner, tt.repo, tt.sha)
			if got != tt.want {
				t.Errorf("GetCommitURL(%q, %q, %q) = %q, want %q",
					tt.owner, tt.repo, tt.sha, got, tt.want)
			}
		})
	}
}

func TestGitHubProviderGetTagURL(t *testing.T) {
	provider := NewGitHubWithClient(github.NewClient(nil))

	tests := []struct {
		name  string
		owner string
		repo  string
		tag   string
		want  string
	}{
		{
			name:  "basic tag URL",
			owner: "facebook",
			repo:  "react",
			tag:   "v18.0.0",
			want:  "https://github.com/facebook/react/releases/tag/v18.0.0",
		},
		{
			name:  "different tag",
			owner: "golang",
			repo:  "go",
			tag:   "go1.21.0",
			want:  "https://github.com/golang/go/releases/tag/go1.21.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := provider.GetTagURL(tt.owner, tt.repo, tt.tag)
			if got != tt.want {
				t.Errorf("GetTagURL(%q, %q, %q) = %q, want %q",
					tt.owner, tt.repo, tt.tag, got, tt.want)
			}
		})
	}
}

func TestGitHubProviderImplementsInterface(t *testing.T) {
	var _ Provider = (*GitHubProvider)(nil)
}
