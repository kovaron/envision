package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/ohler55/ojg/jp"
)

// VersionFetcher fetches version info from HTTP endpoints
type VersionFetcher struct {
	client *http.Client
}

// NewVersionFetcher creates a new fetcher with default 10s timeout
func NewVersionFetcher() *VersionFetcher {
	return NewVersionFetcherWithTimeout(10000)
}

// NewVersionFetcherWithTimeout creates a fetcher with custom timeout in milliseconds
func NewVersionFetcherWithTimeout(timeoutMs int) *VersionFetcher {
	return &VersionFetcher{
		client: &http.Client{
			Timeout: time.Duration(timeoutMs) * time.Millisecond,
		},
	}
}

// FetchVersion fetches a URL and extracts the SHA using JSONPath
func (f *VersionFetcher) FetchVersion(url, jsonPath string) (string, error) {
	resp, err := f.client.Get(url)
	if err != nil {
		return "", fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Parse JSONPath expression
	expr, err := jp.ParseString(jsonPath)
	if err != nil {
		return "", fmt.Errorf("invalid JSONPath expression: %w", err)
	}

	// Extract value
	results := expr.Get(data)
	if len(results) == 0 {
		return "", fmt.Errorf("JSONPath '%s' matched no values", jsonPath)
	}

	// Convert result to string
	sha, ok := results[0].(string)
	if !ok {
		return "", fmt.Errorf("JSONPath result is not a string: %v", results[0])
	}

	return sha, nil
}
