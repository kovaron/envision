package services

import (
	"fmt"
	"log"
	"sync"
	"time"

	"go-github-tracker/internal/db"
)

// Poller periodically checks deployment endpoints
type Poller struct {
	db            *db.DB
	detector      *DeploymentDetector
	interval      time.Duration
	stopCh        chan struct{}
	wg            sync.WaitGroup
	commitFetcher *CommitFetcher // NEW: optional
	tagFetcher    *TagFetcher    // NEW: optional
}

// NewPoller creates a new poller with the given interval
func NewPoller(database *db.DB, detector *DeploymentDetector, interval time.Duration) *Poller {
	return &Poller{
		db:       database,
		detector: detector,
		interval: interval,
		stopCh:   make(chan struct{}),
	}
}

// SetCommitFetcher sets the commit fetcher for fetching commits during poll
func (p *Poller) SetCommitFetcher(cf *CommitFetcher) {
	p.commitFetcher = cf
}

// SetTagFetcher sets the tag fetcher for fetching tags during poll
func (p *Poller) SetTagFetcher(tf *TagFetcher) {
	p.tagFetcher = tf
}

// Start begins the polling loop in a goroutine
func (p *Poller) Start() {
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()

		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				_ = p.pollOnce()
			case <-p.stopCh:
				return
			}
		}
	}()
}

// Stop gracefully stops the polling loop
func (p *Poller) Stop() {
	close(p.stopCh)
	p.wg.Wait()
}

// pollOnce checks all repositories, apps, and app_environments
func (p *Poller) pollOnce() error {
	// Fetch commits and tags for all repositories if fetchers are configured
	if p.commitFetcher != nil || p.tagFetcher != nil {
		repos, err := p.db.ListRepositories()
		if err != nil {
			return fmt.Errorf("failed to list repositories: %w", err)
		}

		for _, repo := range repos {
			// Fetch commits if fetcher is configured
			if p.commitFetcher != nil {
				if err := p.commitFetcher.FetchCommits(&repo); err != nil {
					log.Printf("Failed to fetch commits for %s/%s: %v", repo.RepoOwner, repo.RepoName, err)
				}
			}

			// Fetch tags if fetcher is configured
			if p.tagFetcher != nil {
				if err := p.tagFetcher.FetchTags(&repo); err != nil {
					log.Printf("Failed to fetch tags for %s/%s: %v", repo.RepoOwner, repo.RepoName, err)
				}
			}
		}
	}

	// Get all app environments
	appEnvs, err := p.db.ListAllAppEnvironments()
	if err != nil {
		return fmt.Errorf("failed to list app environments: %w", err)
	}

	// Check each app environment
	// Continue even if individual checks fail
	for _, appEnv := range appEnvs {
		_, _ = p.detector.CheckAndRecord(appEnv.ID, "poll")
	}

	return nil
}
