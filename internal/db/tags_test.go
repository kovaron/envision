package db

import (
	"testing"
	"time"

	"go-github-tracker/internal/models"
)

func TestCreateTag(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository first
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create a lightweight tag
	tag := &models.Tag{
		RepoID:  repo.ID,
		Name:    "v1.0.0",
		SHA:     "abc123def456",
		TagType: "lightweight",
		HTMLURL: "https://github.com/golang/go/releases/tag/v1.0.0",
	}

	err = db.CreateTag(tag)
	if err != nil {
		t.Fatalf("CreateTag failed: %v", err)
	}

	if tag.ID == 0 {
		t.Error("expected tag.ID to be set after creation")
	}

	// Try to create duplicate - should fail
	duplicate := &models.Tag{
		RepoID:  repo.ID,
		Name:    "v1.0.0",
		SHA:     "different123",
		TagType: "lightweight",
	}
	err = db.CreateTag(duplicate)
	if err == nil {
		t.Error("expected error when creating duplicate tag, got nil")
	}
}

func TestGetTag(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create an annotated tag
	now := time.Now().Truncate(time.Second)
	tag := &models.Tag{
		RepoID:     repo.ID,
		Name:       "v2.0.0",
		SHA:        "def456ghi789",
		TagType:    "annotated",
		TaggerName: "Jane Smith",
		TaggerDate: &now,
		HTMLURL:    "https://github.com/golang/go/releases/tag/v2.0.0",
	}
	if err := db.CreateTag(tag); err != nil {
		t.Fatalf("failed to create tag: %v", err)
	}

	// Get the tag
	fetched, err := db.GetTag(repo.ID, "v2.0.0")
	if err != nil {
		t.Fatalf("GetTag failed: %v", err)
	}

	if fetched == nil {
		t.Fatal("expected tag to be found, got nil")
	}

	if fetched.Name != "v2.0.0" {
		t.Errorf("expected Name 'v2.0.0', got '%s'", fetched.Name)
	}
	if fetched.SHA != "def456ghi789" {
		t.Errorf("expected SHA 'def456ghi789', got '%s'", fetched.SHA)
	}
	if fetched.TagType != "annotated" {
		t.Errorf("expected TagType 'annotated', got '%s'", fetched.TagType)
	}
	if fetched.TaggerName != "Jane Smith" {
		t.Errorf("expected TaggerName 'Jane Smith', got '%s'", fetched.TaggerName)
	}
	if fetched.TaggerDate == nil {
		t.Error("expected TaggerDate to be set, got nil")
	} else if !fetched.TaggerDate.Equal(now) {
		t.Errorf("expected TaggerDate %v, got %v", now, *fetched.TaggerDate)
	}
	if fetched.HTMLURL != "https://github.com/golang/go/releases/tag/v2.0.0" {
		t.Errorf("expected HTMLURL 'https://github.com/golang/go/releases/tag/v2.0.0', got '%s'", fetched.HTMLURL)
	}

	// Try to get non-existent tag
	notFound, err := db.GetTag(repo.ID, "nonexistent")
	if err != nil {
		t.Fatalf("GetTag failed for non-existent tag: %v", err)
	}
	if notFound != nil {
		t.Error("expected nil for non-existent tag, got a tag")
	}
}

func TestListTags(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create multiple tags
	tagNames := []string{"v1.0.0", "v1.1.0", "v1.2.0", "v2.0.0", "v2.1.0"}
	for i, name := range tagNames {
		tag := &models.Tag{
			RepoID:  repo.ID,
			Name:    name,
			SHA:     string(rune('a'+i)) + "bc123",
			TagType: "lightweight",
		}
		if err := db.CreateTag(tag); err != nil {
			t.Fatalf("failed to create tag %s: %v", name, err)
		}
	}

	// List all tags
	tags, err := db.ListTags(repo.ID)
	if err != nil {
		t.Fatalf("ListTags failed: %v", err)
	}

	if len(tags) != 5 {
		t.Errorf("expected 5 tags, got %d", len(tags))
	}

	// Verify all expected tags are present
	foundNames := make(map[string]bool)
	for _, tag := range tags {
		foundNames[tag.Name] = true
	}
	for _, expectedName := range tagNames {
		if !foundNames[expectedName] {
			t.Errorf("expected to find tag %s, but it was not in the list", expectedName)
		}
	}

	// Test with empty repository (no tags)
	repo2 := &models.Repository{RepoOwner: "test", RepoName: "empty"}
	if err := db.CreateRepository(repo2); err != nil {
		t.Fatalf("failed to create second repository: %v", err)
	}

	emptyTags, err := db.ListTags(repo2.ID)
	if err != nil {
		t.Fatalf("ListTags for empty repo failed: %v", err)
	}

	if len(emptyTags) != 0 {
		t.Errorf("expected 0 tags for empty repo, got %d", len(emptyTags))
	}
}

func TestUpsertTag(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Upsert a new tag
	tag := &models.Tag{
		RepoID:  repo.ID,
		Name:    "v1.5.0",
		SHA:     "abc123def456",
		TagType: "lightweight",
		HTMLURL: "https://github.com/golang/go/releases/tag/v1.5.0",
	}

	err = db.UpsertTag(tag)
	if err != nil {
		t.Fatalf("UpsertTag failed: %v", err)
	}

	// Verify it was inserted
	fetched, err := db.GetTag(repo.ID, "v1.5.0")
	if err != nil {
		t.Fatalf("GetTag failed: %v", err)
	}
	if fetched.SHA != "abc123def456" {
		t.Errorf("expected SHA 'abc123def456', got '%s'", fetched.SHA)
	}
	if fetched.TagType != "lightweight" {
		t.Errorf("expected TagType 'lightweight', got '%s'", fetched.TagType)
	}

	// Upsert the same tag name with different data (should update)
	now := time.Now().Truncate(time.Second)
	tag.SHA = "newsha999"
	tag.TagType = "annotated"
	tag.TaggerName = "John Doe"
	tag.TaggerDate = &now
	err = db.UpsertTag(tag)
	if err != nil {
		t.Fatalf("UpsertTag (update) failed: %v", err)
	}

	// Verify it was updated
	fetched2, err := db.GetTag(repo.ID, "v1.5.0")
	if err != nil {
		t.Fatalf("GetTag after update failed: %v", err)
	}
	if fetched2.SHA != "newsha999" {
		t.Errorf("expected SHA 'newsha999', got '%s'", fetched2.SHA)
	}
	if fetched2.TagType != "annotated" {
		t.Errorf("expected TagType 'annotated', got '%s'", fetched2.TagType)
	}
	if fetched2.TaggerName != "John Doe" {
		t.Errorf("expected TaggerName 'John Doe', got '%s'", fetched2.TaggerName)
	}

	// Verify there's still only one tag with this name
	tags, err := db.ListTags(repo.ID)
	if err != nil {
		t.Fatalf("ListTags failed: %v", err)
	}
	if len(tags) != 1 {
		t.Errorf("expected 1 tag after upsert, got %d", len(tags))
	}
}

func TestGetTagBySHA(t *testing.T) {
	db, err := NewInMemory()
	if err != nil {
		t.Fatalf("failed to create in-memory db: %v", err)
	}
	defer db.Close()

	if err := db.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	// Create a repository
	repo := &models.Repository{RepoOwner: "golang", RepoName: "go"}
	if err := db.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create tags with different SHAs
	tags := []*models.Tag{
		{
			RepoID:  repo.ID,
			Name:    "v1.0.0",
			SHA:     "sha111",
			TagType: "lightweight",
		},
		{
			RepoID:  repo.ID,
			Name:    "v2.0.0",
			SHA:     "sha222",
			TagType: "annotated",
		},
	}

	for _, tag := range tags {
		if err := db.CreateTag(tag); err != nil {
			t.Fatalf("failed to create tag %s: %v", tag.Name, err)
		}
	}

	// Get tag by SHA
	fetched, err := db.GetTagBySHA(repo.ID, "sha222")
	if err != nil {
		t.Fatalf("GetTagBySHA failed: %v", err)
	}

	if fetched == nil {
		t.Fatal("expected tag to be found, got nil")
	}

	if fetched.Name != "v2.0.0" {
		t.Errorf("expected Name 'v2.0.0', got '%s'", fetched.Name)
	}
	if fetched.SHA != "sha222" {
		t.Errorf("expected SHA 'sha222', got '%s'", fetched.SHA)
	}

	// Try to get non-existent SHA
	notFound, err := db.GetTagBySHA(repo.ID, "nonexistent")
	if err != nil {
		t.Fatalf("GetTagBySHA failed for non-existent SHA: %v", err)
	}
	if notFound != nil {
		t.Error("expected nil for non-existent SHA, got a tag")
	}

	// Create another repo and verify tags are isolated
	repo2 := &models.Repository{RepoOwner: "test", RepoName: "repo2"}
	if err := db.CreateRepository(repo2); err != nil {
		t.Fatalf("failed to create second repository: %v", err)
	}

	// Should not find tag from repo1 when querying repo2
	wrongRepo, err := db.GetTagBySHA(repo2.ID, "sha111")
	if err != nil {
		t.Fatalf("GetTagBySHA failed for wrong repo: %v", err)
	}
	if wrongRepo != nil {
		t.Error("expected nil when querying tag from different repo, got a tag")
	}
}
