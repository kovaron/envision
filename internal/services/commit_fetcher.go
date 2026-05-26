package services

import (
	"log"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/issues"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/providers"
)

type CommitFetcher struct {
	db      *db.DB
	pm      *providers.ProviderManager
	matcher *issues.Matcher
}

func NewCommitFetcher(database *db.DB, pm *providers.ProviderManager, matcher *issues.Matcher) *CommitFetcher {
	return &CommitFetcher{
		db:      database,
		pm:      pm,
		matcher: matcher,
	}
}

// FetchCommits fetches commits for a repository from its provider
func (cf *CommitFetcher) FetchCommits(repo *models.Repository) error {
	provider := cf.pm.Get(repo.Provider)
	if provider == nil {
		log.Printf("No provider registered for %s", repo.Provider)
		return nil
	}

	// Fetch commits since last fetch time
	var since *time.Time
	if repo.LastFetchedAt != nil {
		since = repo.LastFetchedAt
	}

	commits, err := provider.FetchCommits(repo.RepoOwner, repo.RepoName, since)
	if err != nil {
		return err
	}

	// Store commits and process issues
	for _, commit := range commits {
		commit.RepoID = repo.ID
		if err := cf.db.UpsertCommit(commit); err != nil {
			log.Printf("Failed to upsert commit %s: %v", commit.SHA, err)
			continue
		}

		// Get the commit with ID for issue processing
		stored, err := cf.db.GetCommit(repo.ID, commit.SHA)
		if err != nil {
			continue
		}

		// Process issues from commit message
		if cf.matcher != nil {
			cf.matcher.ProcessCommit(stored)
		}
	}

	// Update last fetched time
	cf.db.UpdateRepositoryLastFetched(repo.ID, time.Now())

	return nil
}
