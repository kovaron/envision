package services

import (
	"log"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/providers"
)

type TagFetcher struct {
	db *db.DB
	pm *providers.ProviderManager
}

func NewTagFetcher(database *db.DB, pm *providers.ProviderManager) *TagFetcher {
	return &TagFetcher{
		db: database,
		pm: pm,
	}
}

// FetchTags fetches tags for a repository from its provider
func (tf *TagFetcher) FetchTags(repo *models.Repository) error {
	provider := tf.pm.Get(repo.Provider)
	if provider == nil {
		log.Printf("No provider registered for %s", repo.Provider)
		return nil
	}

	tags, err := provider.FetchTags(repo.RepoOwner, repo.RepoName)
	if err != nil {
		return err
	}

	// Store tags
	for _, tag := range tags {
		tag.RepoID = repo.ID
		if err := tf.db.UpsertTag(tag); err != nil {
			log.Printf("Failed to upsert tag %s: %v", tag.Name, err)
		}
	}

	return nil
}

// GetTagsMap returns a map of SHA to Tag for a repository
func (tf *TagFetcher) GetTagsMap(repoID int64) (map[string]*models.Tag, error) {
	tags, err := tf.db.ListTags(repoID)
	if err != nil {
		return nil, err
	}

	result := make(map[string]*models.Tag)
	for _, tag := range tags {
		result[tag.SHA] = tag
	}
	return result, nil
}
