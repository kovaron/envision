package services

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFetchVersionFromURL(t *testing.T) {
	// Create mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"git": {"sha": "abc123def456"}}`))
	}))
	defer server.Close()

	fetcher := NewVersionFetcher()

	sha, err := fetcher.FetchVersion(server.URL, "$.git.sha")
	if err != nil {
		t.Fatalf("FetchVersion failed: %v", err)
	}

	if sha != "abc123def456" {
		t.Errorf("expected sha 'abc123def456', got '%s'", sha)
	}
}

func TestFetchVersionNestedPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"version": {"commit": {"id": "xyz789"}}}`))
	}))
	defer server.Close()

	fetcher := NewVersionFetcher()

	sha, err := fetcher.FetchVersion(server.URL, "$.version.commit.id")
	if err != nil {
		t.Fatalf("FetchVersion failed: %v", err)
	}

	if sha != "xyz789" {
		t.Errorf("expected sha 'xyz789', got '%s'", sha)
	}
}

func TestFetchVersionServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	fetcher := NewVersionFetcher()

	_, err := fetcher.FetchVersion(server.URL, "$.sha")
	if err == nil {
		t.Error("expected error for server error response")
	}
}

func TestFetchVersionInvalidJSONPath(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"other": "data"}`))
	}))
	defer server.Close()

	fetcher := NewVersionFetcher()

	_, err := fetcher.FetchVersion(server.URL, "$.nonexistent.path")
	if err == nil {
		t.Error("expected error for invalid JSONPath")
	}
}

func TestFetchVersionTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Simulate slow response - sleep longer than the client timeout
		time.Sleep(100 * time.Millisecond)
		w.Write([]byte(`{"sha": "abc123"}`))
	}))
	defer server.Close()

	fetcher := NewVersionFetcherWithTimeout(10) // 10ms timeout (less than 100ms sleep)

	_, err := fetcher.FetchVersion(server.URL, "$.sha")
	if err == nil {
		t.Error("expected timeout error")
	}
}
