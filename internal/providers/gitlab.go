package providers

import (
	"crypto/md5"
	"fmt"
	"strings"
	"time"

	"github.com/xanzy/go-gitlab"

	"go-github-tracker/internal/models"
)

type GitLabProvider struct {
	client  *gitlab.Client
	baseURL string
}

func NewGitLab(token string, baseURL string) (*GitLabProvider, error) {
	if baseURL == "" {
		baseURL = "https://gitlab.com"
	}

	client, err := gitlab.NewClient(token, gitlab.WithBaseURL(baseURL+"/api/v4"))
	if err != nil {
		return nil, err
	}

	return &GitLabProvider{client: client, baseURL: baseURL}, nil
}

func NewGitLabWithClient(client *gitlab.Client, baseURL string) *GitLabProvider {
	if baseURL == "" {
		baseURL = "https://gitlab.com"
	}
	return &GitLabProvider{client: client, baseURL: baseURL}
}

func (g *GitLabProvider) GetName() string { return "gitlab" }
func (g *GitLabProvider) GetDisplayName() string { return "GitLab" }

func (g *GitLabProvider) FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error) {
	projectID := owner + "/" + repo
	opts := &gitlab.ListCommitsOptions{
		ListOptions: gitlab.ListOptions{PerPage: 100},
	}
	if since != nil {
		opts.Since = since
	}

	commits, _, err := g.client.Commits.ListCommits(projectID, opts)
	if err != nil {
		return nil, err
	}

	result := make([]*models.Commit, len(commits))
	for i, c := range commits {
		commit := &models.Commit{
			SHA:        c.ID,
			Message:    c.Message,
			AuthorName: c.AuthorName,
			AuthorDate: *c.AuthoredDate,
			HTMLURL:    c.WebURL,
		}
		// Generate Gravatar URL from email
		if c.AuthorEmail != "" {
			hash := md5.Sum([]byte(strings.ToLower(strings.TrimSpace(c.AuthorEmail))))
			commit.AuthorAvatarURL = fmt.Sprintf("https://www.gravatar.com/avatar/%x?d=identicon&s=80", hash)
			// Use email prefix as login if no better option
			if idx := strings.Index(c.AuthorEmail, "@"); idx > 0 {
				commit.AuthorLogin = c.AuthorEmail[:idx]
			}
		}
		result[i] = commit
	}
	return result, nil
}

func (g *GitLabProvider) FetchTags(owner, repo string) ([]*models.Tag, error) {
	projectID := owner + "/" + repo
	tags, _, err := g.client.Tags.ListTags(projectID, &gitlab.ListTagsOptions{
		ListOptions: gitlab.ListOptions{PerPage: 100},
	})
	if err != nil {
		return nil, err
	}

	result := make([]*models.Tag, len(tags))
	for i, t := range tags {
		tag := &models.Tag{
			Name:    t.Name,
			SHA:     t.Commit.ID,
			TagType: "lightweight",
			HTMLURL: g.GetTagURL(owner, repo, t.Name),
		}
		if t.Message != "" {
			tag.TagType = "annotated"
			tag.TaggerName = t.Commit.AuthorName
		}
		result[i] = tag
	}
	return result, nil
}

func (g *GitLabProvider) GetCommitURL(owner, repo, sha string) string {
	return g.baseURL + "/" + owner + "/" + repo + "/-/commit/" + sha
}

func (g *GitLabProvider) GetTagURL(owner, repo, tag string) string {
	return g.baseURL + "/" + owner + "/" + repo + "/-/tags/" + tag
}
