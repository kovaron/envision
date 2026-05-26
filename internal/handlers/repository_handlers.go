package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go-github-tracker/internal/auth"
	"go-github-tracker/internal/models"
)

// IndexData holds data for the index template
type IndexData struct {
	Repositories []models.Repository
	User         *models.User
	Error        string
}

// MatrixCell represents one cell in the deployment matrix
type MatrixCell struct {
	AppID         int64
	AppName       string
	EnvironmentID int64
	EnvName       string
	CurrentSHA    string
	Error         string
	DeployedAt    *time.Time
	// Commit info (looked up from commits table)
	CommitMessage   string
	CommitAuthor    string
	CommitURL       string
	CommitAvatarURL string
	CommitLogin     string
	CommitID        int64
	CommitIssues    []*models.CommitIssue
}

// TimelineEvent represents a deployment event in the timeline
type TimelineEvent struct {
	ID              int64
	AppName         string
	EnvironmentName string
	SHA             string
	DetectedAt      time.Time
	DetectionMethod string
}

// RepositoryViewData holds all data for the repository view template
type RepositoryViewData struct {
	Repository   models.Repository
	Environments []models.Environment
	Apps         []models.App
	Matrix       [][]MatrixCell  // [app_index][env_index]
	Timeline     []TimelineEvent
	User         *models.User
	Error        string
}

// RepositorySettingsData holds data for the repository settings template
type RepositorySettingsData struct {
	Repository    models.Repository
	Environments  []models.Environment
	Apps          []AppWithEnvironments
	IssuePatterns []*models.IssuePattern
	Error         string
	Success       string
}

// AppWithEnvironments combines an app with its environment configurations
type AppWithEnvironments struct {
	App             models.App
	AppEnvironments []models.AppEnvironment
}

// HandleIndex handles GET / (list) and POST / (create)
func (h *Handler) HandleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		h.createRepository(w, r)
		return
	}

	h.listRepositories(w, r)
}

func (h *Handler) listRepositories(w http.ResponseWriter, r *http.Request) {
	repos, err := h.db.ListRepositories()
	if err != nil {
		h.render(w, "index.html", IndexData{Error: err.Error()})
		return
	}

	user := auth.GetUserFromContext(r.Context())

	h.render(w, "index.html", IndexData{
		Repositories: repos,
		User:         user,
	})
}

func (h *Handler) createRepository(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.render(w, "index.html", IndexData{Error: "Failed to parse form"})
		return
	}

	user := auth.GetUserFromContext(r.Context())

	owner := r.FormValue("repo_owner")
	name := r.FormValue("repo_name")
	provider := r.FormValue("provider")
	if provider == "" {
		provider = "github" // Default to GitHub
	}

	if owner == "" || name == "" {
		repos, _ := h.db.ListRepositories()
		h.render(w, "index.html", IndexData{
			Repositories: repos,
			User:         user,
			Error:        "Owner and name are required",
		})
		return
	}

	// Note: Provider configuration is checked at fetch time, not here.
	// This allows users to create repository entries first, then configure integrations.
	// The warning about missing integration will appear when trying to fetch commits.

	repo := &models.Repository{
		RepoOwner: owner,
		RepoName:  name,
		Provider:  provider,
	}

	if err := h.db.CreateRepository(repo); err != nil {
		repos, _ := h.db.ListRepositories()
		h.render(w, "index.html", IndexData{
			Repositories: repos,
			User:         user,
			Error:        err.Error(),
		})
		return
	}

	// Fetch initial commits (up to 100)
	if h.commitFetcher != nil {
		if err := h.commitFetcher.FetchCommits(repo); err != nil {
			// Log the error but continue - the repo is created, commits can be fetched later
			fmt.Printf("Warning: Failed to fetch initial commits for %s/%s: %v\n", owner, name, err)
		}
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d", repo.ID))
}

// HandleRepositoryView shows the deployment matrix and timeline for a repository
func (h *Handler) HandleRepositoryView(w http.ResponseWriter, r *http.Request) {
	// Parse repo ID from URL path (/repo/{id})
	pathParts := strings.TrimPrefix(r.URL.Path, "/repo/")
	repoID, err := strconv.ParseInt(pathParts, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Load repository
	repo, err := h.db.GetRepository(repoID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	user := auth.GetUserFromContext(r.Context())

	// Load environments
	environments, err := h.db.ListEnvironmentsByRepository(repoID)
	if err != nil {
		h.render(w, "repository_view.html", RepositoryViewData{
			Repository: *repo,
			User:       user,
			Error:      "Failed to load environments: " + err.Error(),
		})
		return
	}

	// Load apps
	apps, err := h.db.ListAppsByRepository(repoID)
	if err != nil {
		h.render(w, "repository_view.html", RepositoryViewData{
			Repository: *repo,
			User:       user,
			Error:      "Failed to load apps: " + err.Error(),
		})
		return
	}

	// Build matrix
	matrix := h.buildMatrix(apps, environments, repoID)

	// Load timeline (last 20 deployment events with app and environment names)
	timeline := []TimelineEvent{}
	events, err := h.db.ListDeploymentEventsByRepository(repoID, 20, 0)
	if err != nil {
		h.render(w, "repository_view.html", RepositoryViewData{
			Repository:   *repo,
			Environments: environments,
			Apps:         apps,
			Matrix:       matrix,
			User:         user,
			Error:        "Failed to load timeline: " + err.Error(),
		})
		return
	}

	// For each event, we need to get app and environment names
	for _, event := range events {
		// Get app environment to find app and environment IDs
		appEnv := &models.AppEnvironment{}
		err := h.db.QueryRow(
			"SELECT app_id, environment_id FROM app_environments WHERE id = ?",
			event.AppEnvironmentID,
		).Scan(&appEnv.AppID, &appEnv.EnvironmentID)

		if err != nil {
			continue // Skip if we can't find the app environment
		}

		// Get app name
		app, err := h.db.GetApp(appEnv.AppID)
		if err != nil {
			continue
		}

		// Get environment name
		envName := ""
		for _, env := range environments {
			if env.ID == appEnv.EnvironmentID {
				envName = env.Name
				break
			}
		}

		timeline = append(timeline, TimelineEvent{
			ID:              event.ID,
			AppName:         app.Name,
			EnvironmentName: envName,
			SHA:             event.SHA,
			DetectedAt:      event.DetectedAt,
			DetectionMethod: event.DetectionMethod,
		})
	}

	h.render(w, "repository_view.html", RepositoryViewData{
		Repository:   *repo,
		Environments: environments,
		Apps:         apps,
		Matrix:       matrix,
		Timeline:     timeline,
		User:         user,
	})
}

// HandleRepositorySettings shows and processes the settings form for a repository
func (h *Handler) HandleRepositorySettings(w http.ResponseWriter, r *http.Request) {
	// Parse repo ID from URL path (/repo/{id}/settings)
	pathParts := strings.TrimPrefix(r.URL.Path, "/repo/")
	pathParts = strings.TrimSuffix(pathParts, "/settings")
	repoID, err := strconv.ParseInt(pathParts, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if r.Method == http.MethodPost {
		h.processSettingsForm(w, r, repoID)
		return
	}

	h.showSettingsForm(w, r, repoID, "", "")
}

func (h *Handler) showSettingsForm(w http.ResponseWriter, r *http.Request, repoID int64, errorMsg, successMsg string) {
	// Load repository
	repo, err := h.db.GetRepository(repoID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Load environments
	environments, err := h.db.ListEnvironmentsByRepository(repoID)
	if err != nil {
		h.render(w, "settings.html", RepositorySettingsData{
			Repository: *repo,
			Error:      "Failed to load environments: " + err.Error(),
		})
		return
	}

	// Load apps
	apps, err := h.db.ListAppsByRepository(repoID)
	if err != nil {
		h.render(w, "settings.html", RepositorySettingsData{
			Repository:   *repo,
			Environments: environments,
			Error:        "Failed to load apps: " + err.Error(),
		})
		return
	}

	// Build apps with their environment configurations
	appsWithEnvs := []AppWithEnvironments{}
	for _, app := range apps {
		appEnvs, err := h.db.ListAppEnvironmentsByApp(app.ID)
		if err != nil {
			h.render(w, "settings.html", RepositorySettingsData{
				Repository:   *repo,
				Environments: environments,
				Error:        "Failed to load app environments: " + err.Error(),
			})
			return
		}

		appsWithEnvs = append(appsWithEnvs, AppWithEnvironments{
			App:             app,
			AppEnvironments: appEnvs,
		})
	}

	// Load issue patterns
	issuePatterns, err := h.db.ListIssuePatterns(repoID)
	if err != nil {
		h.render(w, "settings.html", RepositorySettingsData{
			Repository:   *repo,
			Environments: environments,
			Apps:         appsWithEnvs,
			Error:        "Failed to load issue patterns: " + err.Error(),
		})
		return
	}

	h.render(w, "settings.html", RepositorySettingsData{
		Repository:    *repo,
		Environments:  environments,
		Apps:          appsWithEnvs,
		IssuePatterns: issuePatterns,
		Error:         errorMsg,
		Success:       successMsg,
	})
}

func (h *Handler) processSettingsForm(w http.ResponseWriter, r *http.Request, repoID int64) {
	if err := r.ParseForm(); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to parse form", "")
		return
	}

	action := r.FormValue("action")

	switch action {
	case "add_environment":
		h.addEnvironment(w, r, repoID)
	case "update_environment":
		h.updateEnvironment(w, r, repoID)
	case "delete_environment":
		h.deleteEnvironment(w, r, repoID)
	case "reorder_environments":
		h.reorderEnvironments(w, r, repoID)
	case "add_app":
		h.addApp(w, r, repoID)
	case "update_app":
		h.updateApp(w, r, repoID)
	case "add_pattern":
		h.addPattern(w, r, repoID)
	case "update_repository":
		h.updateRepository(w, r, repoID)
	default:
		h.showSettingsForm(w, r, repoID, "Unknown action", "")
	}
}

func (h *Handler) addEnvironment(w http.ResponseWriter, r *http.Request, repoID int64) {
	name := r.FormValue("env_name")
	orderStr := r.FormValue("env_order")

	if name == "" {
		h.showSettingsForm(w, r, repoID, "Environment name is required", "")
		return
	}

	order := 0
	if orderStr != "" {
		var err error
		order, err = strconv.Atoi(orderStr)
		if err != nil {
			h.showSettingsForm(w, r, repoID, "Invalid display order", "")
			return
		}
	}

	env := &models.Environment{
		RepositoryID: repoID,
		Name:         name,
		DisplayOrder: order,
	}

	if err := h.db.CreateEnvironment(env); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to create environment: "+err.Error(), "")
		return
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

func (h *Handler) updateEnvironment(w http.ResponseWriter, r *http.Request, repoID int64) {
	envIDStr := r.FormValue("env_id")
	envID, err := strconv.ParseInt(envIDStr, 10, 64)
	if err != nil {
		h.showSettingsForm(w, r, repoID, "Invalid environment ID", "")
		return
	}

	name := r.FormValue("env_name")
	orderStr := r.FormValue("env_order")

	if name == "" {
		h.showSettingsForm(w, r, repoID, "Environment name is required", "")
		return
	}

	order := 0
	if orderStr != "" {
		order, err = strconv.Atoi(orderStr)
		if err != nil {
			h.showSettingsForm(w, r, repoID, "Invalid display order", "")
			return
		}
	}

	env := &models.Environment{
		ID:           envID,
		RepositoryID: repoID,
		Name:         name,
		DisplayOrder: order,
	}

	if err := h.db.UpdateEnvironment(env); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to update environment: "+err.Error(), "")
		return
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

func (h *Handler) deleteEnvironment(w http.ResponseWriter, r *http.Request, repoID int64) {
	envIDStr := r.FormValue("env_id")
	envID, err := strconv.ParseInt(envIDStr, 10, 64)
	if err != nil {
		h.showSettingsForm(w, r, repoID, "Invalid environment ID", "")
		return
	}

	if err := h.db.DeleteEnvironment(envID); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to delete environment: "+err.Error(), "")
		return
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

func (h *Handler) reorderEnvironments(w http.ResponseWriter, r *http.Request, repoID int64) {
	// Parse order data from form (comma-separated list of env IDs in new order)
	orderData := r.FormValue("env_order_data")
	if orderData == "" {
		h.showSettingsForm(w, r, repoID, "No order data provided", "")
		return
	}

	ids := strings.Split(orderData, ",")
	orders := make(map[int64]int)
	for i, idStr := range ids {
		id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
		if err != nil {
			continue
		}
		orders[id] = i
	}

	if err := h.db.UpdateEnvironmentOrders(orders); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to reorder environments: "+err.Error(), "")
		return
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

func (h *Handler) updateRepository(w http.ResponseWriter, r *http.Request, repoID int64) {
	owner := r.FormValue("repo_owner")
	name := r.FormValue("repo_name")
	provider := r.FormValue("provider")

	if owner == "" || name == "" {
		h.showSettingsForm(w, r, repoID, "Owner and name are required", "")
		return
	}

	repo, err := h.db.GetRepository(repoID)
	if err != nil {
		h.showSettingsForm(w, r, repoID, "Repository not found", "")
		return
	}

	repo.RepoOwner = owner
	repo.RepoName = name
	repo.Provider = provider

	if err := h.db.UpdateRepository(repo); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to update repository: "+err.Error(), "")
		return
	}

	h.showSettingsForm(w, r, repoID, "", "Repository updated successfully")
}

func (h *Handler) addApp(w http.ResponseWriter, r *http.Request, repoID int64) {
	appName := r.FormValue("app_name")

	if appName == "" {
		h.showSettingsForm(w, r, repoID, "App name is required", "")
		return
	}

	// Create the app
	app := &models.App{
		RepositoryID: repoID,
		Name:         appName,
	}

	if err := h.db.CreateApp(app); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to create app: "+err.Error(), "")
		return
	}

	// Get all environments for this repository
	environments, err := h.db.ListEnvironmentsByRepository(repoID)
	if err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to load environments: "+err.Error(), "")
		return
	}

	// Create app_environments for each environment
	for _, env := range environments {
		urlFieldName := fmt.Sprintf("url_%d", env.ID)
		jsonPathFieldName := fmt.Sprintf("jsonpath_%d", env.ID)

		versionURL := r.FormValue(urlFieldName)
		jsonPath := r.FormValue(jsonPathFieldName)

		// Only create app_environment if URL is provided
		if versionURL != "" {
			appEnv := &models.AppEnvironment{
				AppID:         app.ID,
				EnvironmentID: env.ID,
				VersionURL:    versionURL,
				JSONPath:      jsonPath,
			}

			if err := h.db.CreateAppEnvironment(appEnv); err != nil {
				h.showSettingsForm(w, r, repoID, "Failed to create app environment: "+err.Error(), "")
				return
			}
		}
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

func (h *Handler) updateApp(w http.ResponseWriter, r *http.Request, repoID int64) {
	appIDStr := r.FormValue("app_id")
	appID, err := strconv.ParseInt(appIDStr, 10, 64)
	if err != nil {
		h.showSettingsForm(w, r, repoID, "Invalid app ID", "")
		return
	}

	// Get all environments for this repository
	environments, err := h.db.ListEnvironmentsByRepository(repoID)
	if err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to load environments: "+err.Error(), "")
		return
	}

	// Update app_environments for each environment
	for _, env := range environments {
		urlFieldName := fmt.Sprintf("url_%d", env.ID)
		jsonPathFieldName := fmt.Sprintf("jsonpath_%d", env.ID)

		versionURL := r.FormValue(urlFieldName)
		jsonPath := r.FormValue(jsonPathFieldName)

		// Get existing app_environment
		appEnv, err := h.db.GetAppEnvironmentByAppAndEnv(appID, env.ID)
		if err != nil {
			h.showSettingsForm(w, r, repoID, "Failed to get app environment: "+err.Error(), "")
			return
		}

		if versionURL != "" {
			if appEnv == nil {
				// Create new app_environment
				newAppEnv := &models.AppEnvironment{
					AppID:         appID,
					EnvironmentID: env.ID,
					VersionURL:    versionURL,
					JSONPath:      jsonPath,
				}
				if err := h.db.CreateAppEnvironment(newAppEnv); err != nil {
					h.showSettingsForm(w, r, repoID, "Failed to create app environment: "+err.Error(), "")
					return
				}
			} else {
				// Update existing app_environment
				appEnv.VersionURL = versionURL
				appEnv.JSONPath = jsonPath
				if err := h.db.UpdateAppEnvironment(appEnv); err != nil {
					h.showSettingsForm(w, r, repoID, "Failed to update app environment: "+err.Error(), "")
					return
				}
			}
		} else if appEnv != nil {
			// Delete app_environment if URL is empty
			if err := h.db.DeleteAppEnvironment(appEnv.ID); err != nil {
				h.showSettingsForm(w, r, repoID, "Failed to delete app environment: "+err.Error(), "")
				return
			}
		}
	}

	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

func (h *Handler) addPattern(w http.ResponseWriter, r *http.Request, repoID int64) {
	name := r.FormValue("pattern_name")
	regex := r.FormValue("regex_pattern")
	baseURL := r.FormValue("base_url")

	if name == "" || regex == "" || baseURL == "" {
		h.showSettingsForm(w, r, repoID, "All pattern fields are required", "")
		return
	}

	pattern := &models.IssuePattern{
		RepoID:       repoID,
		Name:         name,
		RegexPattern: regex,
		BaseURL:      baseURL,
	}
	if err := h.db.CreateIssuePattern(pattern); err != nil {
		h.showSettingsForm(w, r, repoID, "Failed to create pattern: "+err.Error(), "")
		return
	}
	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

// HandleDeleteRepository handles POST /repo/{id}/delete
func (h *Handler) HandleDeleteRepository(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse repo ID from URL path (/repo/{id}/delete)
	pathParts := strings.TrimPrefix(r.URL.Path, "/repo/")
	pathParts = strings.TrimSuffix(pathParts, "/delete")
	repoID, err := strconv.ParseInt(pathParts, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Delete the repository
	if err := h.db.DeleteRepository(repoID); err != nil {
		http.Error(w, "Failed to delete repository", http.StatusInternalServerError)
		return
	}

	// Redirect to home page
	h.redirect(w, r, "/")
}

// HandleDeleteApp handles POST /repo/{repoId}/app/{appId}/delete
func (h *Handler) HandleDeleteApp(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse repo ID and app ID from URL path (/repo/{repoId}/app/{appId}/delete)
	pathParts := strings.TrimPrefix(r.URL.Path, "/repo/")
	pathParts = strings.TrimSuffix(pathParts, "/delete")
	parts := strings.Split(pathParts, "/app/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}

	repoID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	appID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Delete the app
	if err := h.db.DeleteApp(appID); err != nil {
		http.Error(w, "Failed to delete app", http.StatusInternalServerError)
		return
	}

	// Redirect to settings page
	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

// HandleDeletePattern handles POST /repo/{id}/patterns/{patternId}/delete
func (h *Handler) HandleDeletePattern(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse repo ID and pattern ID from URL path (/repo/{repoId}/patterns/{patternId}/delete)
	pathParts := strings.TrimPrefix(r.URL.Path, "/repo/")
	pathParts = strings.TrimSuffix(pathParts, "/delete")
	parts := strings.Split(pathParts, "/patterns/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}

	repoID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	patternID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Delete the pattern
	if err := h.db.DeleteIssuePattern(patternID); err != nil {
		http.Error(w, "Failed to delete pattern", http.StatusInternalServerError)
		return
	}

	// Redirect to settings page
	h.redirect(w, r, fmt.Sprintf("/repo/%d/settings", repoID))
}

// DeployedEnv represents an environment where a commit is deployed
type DeployedEnv struct {
	Name  string
	Color string // CSS color class
}

// AppDeployment holds deployment info for a single app
type AppDeployment struct {
	AppName string
	Envs    []DeployedEnv
}

// CommitsData holds data for the commits browser template
type CommitsData struct {
	Repository  *models.Repository
	Commits     []*models.Commit
	Tags        map[string][]*models.Tag
	Issues      map[int64][]*models.CommitIssue
	Apps        []models.App                       // All apps for column headers
	Deployments map[string]map[string][]DeployedEnv // SHA -> AppName -> environments
	User        *models.User
	Error       string
	HasMore     bool // indicates if there are more commits
	NextOffset  int  // offset for next page
}

// Commits shows the commit browser for a repository
func (h *Handler) Commits(w http.ResponseWriter, r *http.Request) {
	// Extract repo ID from URL path: /repo/{id}/commits
	path := r.URL.Path
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	repoID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		http.Error(w, "Invalid repository ID", http.StatusBadRequest)
		return
	}

	repo, err := h.db.GetRepository(repoID)
	if err != nil || repo == nil {
		http.Error(w, "Repository not found", http.StatusNotFound)
		return
	}

	// Parse offset from query params
	offsetStr := r.URL.Query().Get("offset")
	offset := 0
	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}
	limit := 50

	// Get commits with limit+1 to check if more exist
	commits, _ := h.db.ListCommits(repoID, limit+1, offset)

	hasMore := len(commits) > limit
	if hasMore {
		commits = commits[:limit] // trim to actual limit
	}

	// Build tags map (SHA -> []Tag) - multiple tags can point to same SHA
	tags, _ := h.db.ListTags(repoID)
	tagsMap := make(map[string][]*models.Tag)
	for _, tag := range tags {
		tagsMap[tag.SHA] = append(tagsMap[tag.SHA], tag)
	}

	// Build issues map (CommitID -> []CommitIssue)
	issuesMap := make(map[int64][]*models.CommitIssue)
	for _, commit := range commits {
		issues, _ := h.db.ListCommitIssues(commit.ID)
		if len(issues) > 0 {
			issuesMap[commit.ID] = issues
		}
	}

	// Build deployments map (full SHA -> AppName -> environments with colors)
	// Match by SHA prefix OR tag name
	deploymentsMap := make(map[string]map[string][]DeployedEnv)
	envColors := []string{
		"bg-gradient-to-r from-blue-500 to-blue-600 text-white shadow-sm shadow-blue-500/30 ring-1 ring-blue-400/50",
		"bg-gradient-to-r from-emerald-500 to-emerald-600 text-white shadow-sm shadow-emerald-500/30 ring-1 ring-emerald-400/50",
		"bg-gradient-to-r from-amber-500 to-amber-600 text-white shadow-sm shadow-amber-500/30 ring-1 ring-amber-400/50",
		"bg-gradient-to-r from-rose-500 to-rose-600 text-white shadow-sm shadow-rose-500/30 ring-1 ring-rose-400/50",
		"bg-gradient-to-r from-violet-500 to-violet-600 text-white shadow-sm shadow-violet-500/30 ring-1 ring-violet-400/50",
		"bg-gradient-to-r from-cyan-500 to-cyan-600 text-white shadow-sm shadow-cyan-500/30 ring-1 ring-cyan-400/50",
	}
	environments, _ := h.db.ListEnvironmentsByRepository(repoID)
	apps, _ := h.db.ListAppsByRepository(repoID)

	// Build env ID -> name and color lookup
	envLookup := make(map[int64]DeployedEnv)
	for i, env := range environments {
		envLookup[env.ID] = DeployedEnv{
			Name:  env.Name,
			Color: envColors[i%len(envColors)],
		}
	}

	// For each app, get app_environments and their latest deployment
	for _, app := range apps {
		appEnvs, _ := h.db.ListAppEnvironmentsByApp(app.ID)
		for _, appEnv := range appEnvs {
			event, err := h.db.GetLatestDeploymentEvent(appEnv.ID)
			if err != nil || event == nil {
				continue
			}

			// Try to find matching commit:
			// 1. First try SHA prefix match
			// 2. If not found, try tag name match
			var commitSHA string
			commit, _ := h.db.GetCommitBySHAPrefix(repoID, event.SHA)
			if commit != nil {
				commitSHA = commit.SHA
			} else {
				// Try tag name match
				tag, _ := h.db.GetTag(repoID, event.SHA)
				if tag != nil {
					commitSHA = tag.SHA
				}
			}

			if commitSHA != "" {
				if env, ok := envLookup[appEnv.EnvironmentID]; ok {
					if deploymentsMap[commitSHA] == nil {
						deploymentsMap[commitSHA] = make(map[string][]DeployedEnv)
					}
					deploymentsMap[commitSHA][app.Name] = append(deploymentsMap[commitSHA][app.Name], env)
				}
			}
		}
	}

	user := auth.GetUserFromContext(r.Context())

	data := CommitsData{
		Repository:  repo,
		Commits:     commits,
		Tags:        tagsMap,
		Issues:      issuesMap,
		Apps:        apps,
		Deployments: deploymentsMap,
		User:        user,
		HasMore:     hasMore,
		NextOffset:  offset + limit,
	}

	h.render(w, "commits.html", data)
}

// HandleRefresh handles POST /repo/{id} - triggers manual sync (commits + deployments)
func (h *Handler) HandleRefresh(w http.ResponseWriter, r *http.Request) {
	// Only accept POST method
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse repo ID from URL path (/repo/{id} or /repo/{id}/refresh)
	pathParts := strings.TrimPrefix(r.URL.Path, "/repo/")
	pathParts = strings.TrimSuffix(pathParts, "/refresh")
	pathParts = strings.TrimSuffix(pathParts, "/")
	repoID, err := strconv.ParseInt(pathParts, 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Get the repository
	repo, err := h.db.GetRepository(repoID)
	if err != nil {
		h.render(w, "repository_view.html", RepositoryViewData{
			Error: "Repository not found",
		})
		return
	}

	var syncErrors []string

	// Try to fetch commits from the provider if available
	if h.commitFetcher != nil {
		if err := h.commitFetcher.FetchCommits(repo); err != nil {
			syncErrors = append(syncErrors, fmt.Sprintf("Commit sync: %v", err))
		}
	}

	// Try to fetch tags from the provider if available
	if h.tagFetcher != nil {
		if err := h.tagFetcher.FetchTags(repo); err != nil {
			syncErrors = append(syncErrors, fmt.Sprintf("Tag sync: %v", err))
		}
	}

	// Reprocess issue patterns for all commits
	if h.issueMatcher != nil {
		if err := h.issueMatcher.ReprocessRepository(repoID); err != nil {
			syncErrors = append(syncErrors, fmt.Sprintf("Issue pattern sync: %v", err))
		}
	}

	// Update last synced timestamp
	h.db.UpdateRepositoryLastSynced(repoID, time.Now())

	// Get all apps for the repository and check deployment status
	apps, err := h.db.ListAppsByRepository(repoID)
	if err != nil {
		syncErrors = append(syncErrors, fmt.Sprintf("Failed to load apps: %v", err))
	} else {
		// For each app, get all app_environments and check them
		for _, app := range apps {
			appEnvs, err := h.db.ListAppEnvironmentsByApp(app.ID)
			if err != nil {
				continue
			}

			// For each app_environment, call detector.CheckAndRecord
			for _, appEnv := range appEnvs {
				_, checkErr := h.detector.CheckAndRecord(appEnv.ID, "manual")
				if checkErr != nil {
					// Only report errors for configured endpoints
					if appEnv.VersionURL != "" {
						syncErrors = append(syncErrors, fmt.Sprintf("%s: %v", app.Name, checkErr))
					}
				}
			}
		}
	}

	// If there were errors, show them on the repository view
	if len(syncErrors) > 0 {
		// Reload and show with errors
		environments, _ := h.db.ListEnvironmentsByRepository(repoID)
		apps, _ := h.db.ListAppsByRepository(repoID)
		user := auth.GetUserFromContext(r.Context())

		// Build matrix
		matrix := h.buildMatrix(apps, environments, repoID)
		timeline := h.buildTimeline(repoID, environments)

		h.render(w, "repository_view.html", RepositoryViewData{
			Repository:   *repo,
			Environments: environments,
			Apps:         apps,
			Matrix:       matrix,
			Timeline:     timeline,
			User:         user,
			Error:        "Sync completed with errors: " + strings.Join(syncErrors, "; "),
		})
		return
	}

	// Redirect back to repository view
	h.redirect(w, r, fmt.Sprintf("/repo/%d", repoID))
}

// buildMatrix creates the deployment matrix for apps and environments
func (h *Handler) buildMatrix(apps []models.App, environments []models.Environment, repoID int64) [][]MatrixCell {
	matrix := make([][]MatrixCell, len(apps))
	for appIdx, app := range apps {
		matrix[appIdx] = make([]MatrixCell, len(environments))
		for envIdx, env := range environments {
			cell := MatrixCell{
				AppID:         app.ID,
				AppName:       app.Name,
				EnvironmentID: env.ID,
				EnvName:       env.Name,
			}

			appEnv, err := h.db.GetAppEnvironmentByAppAndEnv(app.ID, env.ID)
			if err != nil {
				cell.Error = "Config error"
			} else if appEnv == nil {
				cell.Error = "Not configured"
			} else {
				event, err := h.db.GetLatestDeploymentEvent(appEnv.ID)
				if err != nil {
					cell.Error = "Event error"
				} else if event != nil {
					cell.CurrentSHA = event.SHA
					cell.DeployedAt = &event.DetectedAt

					// Try to find matching commit:
					// 1. First try SHA prefix match
					// 2. If not found, try tag name match
					commit, _ := h.db.GetCommitBySHAPrefix(repoID, event.SHA)
					if commit == nil {
						// Try tag name match
						tag, _ := h.db.GetTag(repoID, event.SHA)
						if tag != nil {
							commit, _ = h.db.GetCommit(repoID, tag.SHA)
						}
					}
					if commit != nil {
						cell.CommitMessage = commit.Message
						cell.CommitAuthor = commit.AuthorName
						cell.CommitURL = commit.HTMLURL
						cell.CommitAvatarURL = commit.AuthorAvatarURL
						cell.CommitLogin = commit.AuthorLogin
						cell.CommitID = commit.ID
						// Fetch issues for this commit
						issues, _ := h.db.ListCommitIssues(commit.ID)
						cell.CommitIssues = issues
					}
				}
			}

			matrix[appIdx][envIdx] = cell
		}
	}
	return matrix
}

// buildTimeline creates the deployment timeline for a repository
func (h *Handler) buildTimeline(repoID int64, environments []models.Environment) []TimelineEvent {
	timeline := []TimelineEvent{}
	events, err := h.db.ListDeploymentEventsByRepository(repoID, 20, 0)
	if err != nil {
		return timeline
	}

	for _, event := range events {
		appEnv := &models.AppEnvironment{}
		err := h.db.QueryRow(
			"SELECT app_id, environment_id FROM app_environments WHERE id = ?",
			event.AppEnvironmentID,
		).Scan(&appEnv.AppID, &appEnv.EnvironmentID)

		if err != nil {
			continue
		}

		app, err := h.db.GetApp(appEnv.AppID)
		if err != nil {
			continue
		}

		envName := ""
		for _, env := range environments {
			if env.ID == appEnv.EnvironmentID {
				envName = env.Name
				break
			}
		}

		timeline = append(timeline, TimelineEvent{
			ID:              event.ID,
			AppName:         app.Name,
			EnvironmentName: envName,
			SHA:             event.SHA,
			DetectedAt:      event.DetectedAt,
			DetectionMethod: event.DetectionMethod,
		})
	}
	return timeline
}
