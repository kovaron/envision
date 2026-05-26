package providers

import (
	"context"
	"time"

	"github.com/google/go-github/v60/github"
	"golang.org/x/oauth2"

	"go-github-tracker/internal/models"
)

type GitHubProvider struct {
	client *github.Client
}

func NewGitHub(token string) *GitHubProvider {
	ctx := context.Background()
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	return &GitHubProvider{client: github.NewClient(tc)}
}

func NewGitHubWithClient(client *github.Client) *GitHubProvider {
	return &GitHubProvider{client: client}
}

func (g *GitHubProvider) GetName() string { return "github" }
func (g *GitHubProvider) GetDisplayName() string { return "GitHub" }

func (g *GitHubProvider) FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error) {
	ctx := context.Background()
	opts := &github.CommitsListOptions{
		ListOptions: github.ListOptions{PerPage: 100},
	}
	if since != nil {
		opts.Since = *since
	}

	commits, _, err := g.client.Repositories.ListCommits(ctx, owner, repo, opts)
	if err != nil {
		return nil, err
	}

	result := make([]*models.Commit, len(commits))
	for i, c := range commits {
		commit := &models.Commit{
			SHA:        c.GetSHA(),
			Message:    c.GetCommit().GetMessage(),
			AuthorName: c.GetCommit().GetAuthor().GetName(),
			AuthorDate: c.GetCommit().GetAuthor().GetDate().Time,
			HTMLURL:    c.GetHTMLURL(),
		}
		// Get GitHub user info (avatar, login) if available
		if c.GetAuthor() != nil {
			commit.AuthorLogin = c.GetAuthor().GetLogin()
			commit.AuthorAvatarURL = c.GetAuthor().GetAvatarURL()
		}
		result[i] = commit
	}
	return result, nil
}

func (g *GitHubProvider) FetchTags(owner, repo string) ([]*models.Tag, error) {
	ctx := context.Background()
	tags, _, err := g.client.Repositories.ListTags(ctx, owner, repo, &github.ListOptions{PerPage: 100})
	if err != nil {
		return nil, err
	}

	result := make([]*models.Tag, len(tags))
	for i, t := range tags {
		result[i] = &models.Tag{
			Name:    t.GetName(),
			SHA:     t.GetCommit().GetSHA(),
			TagType: "lightweight",
			HTMLURL: g.GetTagURL(owner, repo, t.GetName()),
		}
	}
	return result, nil
}

func (g *GitHubProvider) GetCommitURL(owner, repo, sha string) string {
	return "https://github.com/" + owner + "/" + repo + "/commit/" + sha
}

func (g *GitHubProvider) GetTagURL(owner, repo, tag string) string {
	return "https://github.com/" + owner + "/" + repo + "/releases/tag/" + tag
}
