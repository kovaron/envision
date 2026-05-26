package services

import (
	"errors"
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/providers"
)

// MockProvider implements the Provider interface for testing
type MockProvider struct {
	name       string
	tags       []*models.Tag
	fetchError error
}

func (m *MockProvider) GetName() string        { return m.name }
func (m *MockProvider) GetDisplayName() string { return m.name }
func (m *MockProvider) FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error) {
	return nil, nil
}
func (m *MockProvider) FetchTags(owner, repo string) ([]*models.Tag, error) {
	if m.fetchError != nil {
		return nil, m.fetchError
	}
	return m.tags, nil
}
func (m *MockProvider) GetCommitURL(owner, repo, sha string) string {
	return ""
}
func (m *MockProvider) GetTagURL(owner, repo, tag string) string {
	return ""
}

func TestNewTagFetcher(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	pm := providers.NewProviderManager()
	tf := NewTagFetcher(database, pm)

	if tf == nil {
		t.Fatal("NewTagFetcher returned nil")
	}
	if tf.db != database {
		t.Error("TagFetcher db not set correctly")
	}
	if tf.pm != pm {
		t.Error("TagFetcher pm not set correctly")
	}
}

func TestFetchTags(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Setup mock provider
	mockTags := []*models.Tag{
		{Name: "v1.0.0", SHA: "sha1", TagType: "lightweight"},
		{Name: "v1.1.0", SHA: "sha2", TagType: "lightweight"},
		{Name: "v2.0.0", SHA: "sha3", TagType: "annotated"},
	}
	mockProvider := &MockProvider{
		name: "github",
		tags: mockTags,
	}

	pm := providers.NewProviderManager()
	pm.Register(mockProvider)

	tf := NewTagFetcher(database, pm)

	// Fetch tags
	err = tf.FetchTags(repo)
	if err != nil {
		t.Fatalf("FetchTags failed: %v", err)
	}

	// Verify tags in database
	tags, err := database.ListTags(repo.ID)
	if err != nil {
		t.Fatalf("failed to list tags: %v", err)
	}

	if len(tags) != 3 {
		t.Errorf("expected 3 tags in db, got %d", len(tags))
	}

	// Verify tag details
	for i, tag := range tags {
		if tag.RepoID != repo.ID {
			t.Errorf("tag %d: expected repo_id %d, got %d", i, repo.ID, tag.RepoID)
		}
		if tag.Name == "" {
			t.Errorf("tag %d: name is empty", i)
		}
		if tag.SHA == "" {
			t.Errorf("tag %d: sha is empty", i)
		}
	}
}

func TestFetchTags_UpsertBehavior(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Insert initial tags
	mockProvider := &MockProvider{
		name: "github",
		tags: []*models.Tag{
			{Name: "v1.0.0", SHA: "sha1", TagType: "lightweight"},
		},
	}

	pm := providers.NewProviderManager()
	pm.Register(mockProvider)
	tf := NewTagFetcher(database, pm)

	// First fetch
	err = tf.FetchTags(repo)
	if err != nil {
		t.Fatalf("first FetchTags failed: %v", err)
	}

	// Update mock provider with updated tag (same name, different SHA)
	mockProvider.tags = []*models.Tag{
		{Name: "v1.0.0", SHA: "sha_updated", TagType: "annotated"},
		{Name: "v2.0.0", SHA: "sha2", TagType: "lightweight"},
	}

	// Second fetch (should update existing and add new)
	err = tf.FetchTags(repo)
	if err != nil {
		t.Fatalf("second FetchTags failed: %v", err)
	}

	// Verify only 2 tags exist (upsert should have updated, not duplicated)
	tags, err := database.ListTags(repo.ID)
	if err != nil {
		t.Fatalf("failed to list tags: %v", err)
	}

	if len(tags) != 2 {
		t.Errorf("expected 2 tags in db, got %d", len(tags))
	}

	// Verify the v1.0.0 tag was updated
	tag, err := database.GetTag(repo.ID, "v1.0.0")
	if err != nil {
		t.Fatalf("failed to get tag: %v", err)
	}
	if tag.SHA != "sha_updated" {
		t.Errorf("expected updated SHA 'sha_updated', got '%s'", tag.SHA)
	}
	if tag.TagType != "annotated" {
		t.Errorf("expected updated TagType 'annotated', got '%s'", tag.TagType)
	}
}

func TestFetchTags_NoProvider(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "unknown-provider",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	pm := providers.NewProviderManager()
	tf := NewTagFetcher(database, pm)

	// Should not error, just log and return nil
	err = tf.FetchTags(repo)
	if err != nil {
		t.Errorf("FetchTags should not error for unknown provider, got: %v", err)
	}
}

func TestFetchTags_ProviderError(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Mock provider that returns an error
	expectedError := errors.New("api rate limit exceeded")
	mockProvider := &MockProvider{
		name:       "github",
		fetchError: expectedError,
	}

	pm := providers.NewProviderManager()
	pm.Register(mockProvider)
	tf := NewTagFetcher(database, pm)

	err = tf.FetchTags(repo)
	if err == nil {
		t.Fatal("expected error from FetchTags, got nil")
	}
	if err != expectedError {
		t.Errorf("expected error %v, got %v", expectedError, err)
	}
}

func TestGetTagsMap(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Insert tags directly
	tags := []*models.Tag{
		{RepoID: repo.ID, Name: "v1.0.0", SHA: "sha1", TagType: "lightweight"},
		{RepoID: repo.ID, Name: "v1.1.0", SHA: "sha2", TagType: "lightweight"},
		{RepoID: repo.ID, Name: "v2.0.0", SHA: "sha3", TagType: "annotated"},
	}
	for _, tag := range tags {
		if err := database.UpsertTag(tag); err != nil {
			t.Fatalf("failed to insert tag: %v", err)
		}
	}

	pm := providers.NewProviderManager()
	tf := NewTagFetcher(database, pm)

	// Get tags map
	tagsMap, err := tf.GetTagsMap(repo.ID)
	if err != nil {
		t.Fatalf("GetTagsMap failed: %v", err)
	}

	if len(tagsMap) != 3 {
		t.Errorf("expected 3 tags in map, got %d", len(tagsMap))
	}

	// Verify tags are keyed by SHA
	if tag, ok := tagsMap["sha1"]; !ok {
		t.Error("expected tag with SHA 'sha1' in map")
	} else if tag.Name != "v1.0.0" {
		t.Errorf("expected tag name 'v1.0.0', got '%s'", tag.Name)
	}

	if tag, ok := tagsMap["sha2"]; !ok {
		t.Error("expected tag with SHA 'sha2' in map")
	} else if tag.Name != "v1.1.0" {
		t.Errorf("expected tag name 'v1.1.0', got '%s'", tag.Name)
	}

	if tag, ok := tagsMap["sha3"]; !ok {
		t.Error("expected tag with SHA 'sha3' in map")
	} else if tag.Name != "v2.0.0" {
		t.Errorf("expected tag name 'v2.0.0', got '%s'", tag.Name)
	}
}

func TestGetTagsMap_EmptyRepository(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	pm := providers.NewProviderManager()
	tf := NewTagFetcher(database, pm)

	// Get tags map for repository with no tags
	tagsMap, err := tf.GetTagsMap(repo.ID)
	if err != nil {
		t.Fatalf("GetTagsMap failed: %v", err)
	}

	if len(tagsMap) != 0 {
		t.Errorf("expected empty map, got %d tags", len(tagsMap))
	}
}

func TestGetTagsMap_MultipleTags_SameSHA(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	repo := &models.Repository{
		RepoOwner: "test-owner",
		RepoName:  "test-repo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Insert tags with same SHA (two tags pointing to same commit)
	tags := []*models.Tag{
		{RepoID: repo.ID, Name: "v1.0.0", SHA: "sha1", TagType: "lightweight"},
		{RepoID: repo.ID, Name: "release-1.0", SHA: "sha1", TagType: "lightweight"},
	}
	for _, tag := range tags {
		if err := database.UpsertTag(tag); err != nil {
			t.Fatalf("failed to insert tag: %v", err)
		}
	}

	pm := providers.NewProviderManager()
	tf := NewTagFetcher(database, pm)

	// Get tags map
	tagsMap, err := tf.GetTagsMap(repo.ID)
	if err != nil {
		t.Fatalf("GetTagsMap failed: %v", err)
	}

	// Map should have 1 entry (later tag overwrites earlier one with same SHA)
	if len(tagsMap) != 1 {
		t.Errorf("expected 1 entry in map, got %d", len(tagsMap))
	}

	// Verify the entry exists for sha1
	if _, ok := tagsMap["sha1"]; !ok {
		t.Error("expected tag with SHA 'sha1' in map")
	}
}
