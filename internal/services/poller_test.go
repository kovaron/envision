package services

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/providers"
)

func setupPollerTestDB(t *testing.T) *db.DB {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}
	return database
}

func TestPoller_PollOnce(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	// Setup test data
	repo := &models.Repository{RepoOwner: "test", RepoName: "repo"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 0}
	database.CreateEnvironment(env)

	// Create mock server that returns different SHAs
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		if callCount == 1 {
			w.Write([]byte(`{"sha": "sha1"}`))
		} else {
			w.Write([]byte(`{"sha": "sha2"}`))
		}
	}))
	defer server.Close()

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    server.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	// Create detector and poller
	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 10*time.Millisecond)

	// First poll should detect sha1
	err := poller.pollOnce()
	if err != nil {
		t.Fatalf("pollOnce failed: %v", err)
	}

	// Verify first deployment was recorded
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Fatalf("expected 1 event after first poll, got %d", len(events))
	}
	if events[0].SHA != "sha1" {
		t.Errorf("expected SHA 'sha1', got '%s'", events[0].SHA)
	}
	if events[0].DetectionMethod != "poll" {
		t.Errorf("expected DetectionMethod 'poll', got '%s'", events[0].DetectionMethod)
	}

	// Sleep to ensure different timestamp
	time.Sleep(10 * time.Millisecond)

	// Second poll should detect sha2
	err = poller.pollOnce()
	if err != nil {
		t.Fatalf("second pollOnce failed: %v", err)
	}

	// Verify second deployment was recorded
	events, _ = database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 2 {
		t.Fatalf("expected 2 events after second poll, got %d", len(events))
	}

	// Verify both SHAs are present (order may vary due to same timestamp)
	shas := make(map[string]bool)
	for _, e := range events {
		shas[e.SHA] = true
	}
	if !shas["sha1"] {
		t.Error("expected to find SHA 'sha1' in events")
	}
	if !shas["sha2"] {
		t.Error("expected to find SHA 'sha2' in events")
	}
}

func TestPoller_PollOnce_ContinuesOnError(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	// Setup test data with two app environments
	repo := &models.Repository{RepoOwner: "test", RepoName: "repo"}
	database.CreateRepository(repo)

	app1 := &models.App{RepositoryID: repo.ID, Name: "app1"}
	database.CreateApp(app1)

	app2 := &models.App{RepositoryID: repo.ID, Name: "app2"}
	database.CreateApp(app2)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 0}
	database.CreateEnvironment(env)

	// First server fails
	server1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server1.Close()

	// Second server succeeds
	server2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"sha": "goodsha"}`))
	}))
	defer server2.Close()

	appEnv1 := &models.AppEnvironment{
		AppID:         app1.ID,
		EnvironmentID: env.ID,
		VersionURL:    server1.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv1)

	appEnv2 := &models.AppEnvironment{
		AppID:         app2.ID,
		EnvironmentID: env.ID,
		VersionURL:    server2.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv2)

	// Create detector and poller
	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 10*time.Millisecond)

	// Poll should continue even if first app environment fails
	err := poller.pollOnce()
	if err != nil {
		t.Fatalf("pollOnce failed: %v", err)
	}

	// Verify only second deployment was recorded
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) != 1 {
		t.Fatalf("expected 1 event (from successful check), got %d", len(events))
	}
	if events[0].SHA != "goodsha" {
		t.Errorf("expected SHA 'goodsha', got '%s'", events[0].SHA)
	}
}

func TestPoller_StartStop(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	// Setup test data
	repo := &models.Repository{RepoOwner: "test", RepoName: "repo"}
	database.CreateRepository(repo)

	app := &models.App{RepositoryID: repo.ID, Name: "frontend"}
	database.CreateApp(app)

	env := &models.Environment{RepositoryID: repo.ID, Name: "Prod", DisplayOrder: 0}
	database.CreateEnvironment(env)

	// Create mock server
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Write([]byte(`{"sha": "autosha"}`))
	}))
	defer server.Close()

	appEnv := &models.AppEnvironment{
		AppID:         app.ID,
		EnvironmentID: env.ID,
		VersionURL:    server.URL,
		JSONPath:      "$.sha",
	}
	database.CreateAppEnvironment(appEnv)

	// Create detector and poller with short interval
	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 10*time.Millisecond)

	// Start poller
	poller.Start()

	// Wait for at least 2-3 polls
	time.Sleep(35 * time.Millisecond)

	// Stop poller
	poller.Stop()

	// Verify at least 2 polls occurred
	events, _ := database.ListDeploymentEventsByRepository(repo.ID, 10, 0)
	if len(events) < 1 {
		t.Fatalf("expected at least 1 event from polling, got %d", len(events))
	}

	// Record call count after stop
	callsAfterStop := callCount

	// Wait a bit more and ensure no more polls occur
	time.Sleep(30 * time.Millisecond)

	if callCount != callsAfterStop {
		t.Errorf("expected no more polls after stop, but call count increased from %d to %d", callsAfterStop, callCount)
	}
}

func TestPoller_StartStop_GracefulShutdown(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	// Create detector and poller
	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 100*time.Millisecond)

	// Start poller
	poller.Start()

	// Stop immediately - should not deadlock
	done := make(chan struct{})
	go func() {
		poller.Stop()
		close(done)
	}()

	// Wait for stop with timeout
	select {
	case <-done:
		// Success
	case <-time.After(1 * time.Second):
		t.Fatal("Stop() did not complete within timeout - possible deadlock")
	}
}

func TestPoller_SetCommitFetcher(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 100*time.Millisecond)

	// Initially, commitFetcher should be nil
	if poller.commitFetcher != nil {
		t.Error("expected commitFetcher to be nil initially")
	}

	// Set commit fetcher
	cf := &CommitFetcher{}
	poller.SetCommitFetcher(cf)

	// Verify it was set
	if poller.commitFetcher == nil {
		t.Error("expected commitFetcher to be set")
	}
	if poller.commitFetcher != cf {
		t.Error("expected commitFetcher to be the one we set")
	}
}

func TestPoller_SetTagFetcher(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 100*time.Millisecond)

	// Initially, tagFetcher should be nil
	if poller.tagFetcher != nil {
		t.Error("expected tagFetcher to be nil initially")
	}

	// Set tag fetcher
	tf := &TagFetcher{}
	poller.SetTagFetcher(tf)

	// Verify it was set
	if poller.tagFetcher == nil {
		t.Error("expected tagFetcher to be set")
	}
	if poller.tagFetcher != tf {
		t.Error("expected tagFetcher to be the one we set")
	}
}

// mockTestProvider is a mock provider for testing poller integration
type mockTestProvider struct {
	commits []*models.Commit
	tags    []*models.Tag
}

func newMockTestProvider() *mockTestProvider {
	return &mockTestProvider{
		commits: make([]*models.Commit, 0),
		tags:    make([]*models.Tag, 0),
	}
}

func (m *mockTestProvider) GetName() string {
	return "github"
}

func (m *mockTestProvider) GetDisplayName() string {
	return "GitHub"
}

func (m *mockTestProvider) FetchCommits(owner, repo string, since *time.Time) ([]*models.Commit, error) {
	// Return a copy of the commits
	result := make([]*models.Commit, len(m.commits))
	for i, c := range m.commits {
		commit := *c
		result[i] = &commit
	}
	return result, nil
}

func (m *mockTestProvider) FetchTags(owner, repo string) ([]*models.Tag, error) {
	// Return a copy of the tags
	result := make([]*models.Tag, len(m.tags))
	for i, t := range m.tags {
		tag := *t
		result[i] = &tag
	}
	return result, nil
}

func (m *mockTestProvider) GetCommitURL(owner, repo, sha string) string {
	return ""
}

func (m *mockTestProvider) GetTagURL(owner, repo, tag string) string {
	return ""
}

func (m *mockTestProvider) SetCommits(commits []*models.Commit) {
	m.commits = commits
}

func (m *mockTestProvider) SetTags(tags []*models.Tag) {
	m.tags = tags
}

func TestPoller_WithCommitAndTagFetchers(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	// Create a test repository with provider
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create a mock provider
	mockProvider := newMockTestProvider()
	mockProvider.SetCommits([]*models.Commit{
		{SHA: "commit1", Message: "First commit", AuthorName: "Alice"},
		{SHA: "commit2", Message: "Second commit", AuthorName: "Bob"},
	})
	mockProvider.SetTags([]*models.Tag{
		{Name: "v1.0.0", SHA: "commit1"},
		{Name: "v1.1.0", SHA: "commit2"},
	})

	// Create provider manager and register mock
	pm := providers.NewProviderManager()
	pm.Register(mockProvider)

	// Create commit and tag fetchers
	cf := NewCommitFetcher(database, pm, nil)
	tf := NewTagFetcher(database, pm)

	// Create detector and poller
	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 100*time.Millisecond)

	// Set the fetchers
	poller.SetCommitFetcher(cf)
	poller.SetTagFetcher(tf)

	// Run one poll cycle
	if err := poller.pollOnce(); err != nil {
		t.Fatalf("pollOnce failed: %v", err)
	}

	// Verify commits were fetched and stored
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}
	if len(commits) != 2 {
		t.Errorf("expected 2 commits, got %d", len(commits))
	}

	// Verify tags were fetched and stored
	tags, err := database.ListTags(repo.ID)
	if err != nil {
		t.Fatalf("failed to list tags: %v", err)
	}
	if len(tags) != 2 {
		t.Errorf("expected 2 tags, got %d", len(tags))
	}

	// Verify the repository's last_fetched_at was updated
	updatedRepo, err := database.GetRepository(repo.ID)
	if err != nil {
		t.Fatalf("failed to get repository: %v", err)
	}
	if updatedRepo.LastFetchedAt == nil {
		t.Error("expected last_fetched_at to be set")
	}
}

func TestPoller_WithoutFetchers(t *testing.T) {
	database := setupPollerTestDB(t)
	defer database.Close()

	// Create a test repository
	repo := &models.Repository{
		RepoOwner: "testowner",
		RepoName:  "testrepo",
		Provider:  "github",
	}
	if err := database.CreateRepository(repo); err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	// Create detector and poller WITHOUT setting fetchers
	detector := NewDeploymentDetector(database, NewVersionFetcher())
	poller := NewPoller(database, detector, 100*time.Millisecond)

	// Run one poll cycle - should not fail even without fetchers
	if err := poller.pollOnce(); err != nil {
		t.Fatalf("pollOnce failed: %v", err)
	}

	// Verify no commits were fetched
	commits, err := database.ListCommits(repo.ID, 10, 0)
	if err != nil {
		t.Fatalf("failed to list commits: %v", err)
	}
	if len(commits) != 0 {
		t.Errorf("expected 0 commits without fetcher, got %d", len(commits))
	}

	// Verify no tags were fetched
	tags, err := database.ListTags(repo.ID)
	if err != nil {
		t.Fatalf("failed to list tags: %v", err)
	}
	if len(tags) != 0 {
		t.Errorf("expected 0 tags without fetcher, got %d", len(tags))
	}
}
