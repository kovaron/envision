package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
	"strings"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/issues"
	"go-github-tracker/internal/providers"
	"go-github-tracker/internal/services"
)

// Handler holds dependencies for HTTP handlers
type Handler struct {
	db              *db.DB
	templates       *template.Template
	fetcher         *services.VersionFetcher
	detector        *services.DeploymentDetector
	commitFetcher   *services.CommitFetcher
	tagFetcher      *services.TagFetcher
	providerManager *providers.ProviderManager
	issueMatcher    *issues.Matcher
}

// NewHandler creates a new handler with dependencies
func NewHandler(database *db.DB, templateDir string) *Handler {
	funcMap := template.FuncMap{
		"split": strings.Split,
		"firstLine": func(s string) string {
			if idx := strings.Index(s, "\n"); idx != -1 {
				return s[:idx]
			}
			return s
		},
	}
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob(filepath.Join(templateDir, "*.html")))
	fetcher := services.NewVersionFetcher()

	return &Handler{
		db:        database,
		templates: tmpl,
		fetcher:   fetcher,
		detector:  services.NewDeploymentDetector(database, fetcher),
	}
}

// SetCommitFetcher sets the commit fetcher for the handler
func (h *Handler) SetCommitFetcher(fetcher *services.CommitFetcher) {
	h.commitFetcher = fetcher
}

// SetTagFetcher sets the tag fetcher for the handler
func (h *Handler) SetTagFetcher(fetcher *services.TagFetcher) {
	h.tagFetcher = fetcher
}

// SetProviderManager sets the provider manager for the handler
func (h *Handler) SetProviderManager(pm *providers.ProviderManager) {
	h.providerManager = pm
}

// SetIssueMatcher sets the issue matcher for the handler
func (h *Handler) SetIssueMatcher(matcher *issues.Matcher) {
	h.issueMatcher = matcher
}

// render is a helper to render templates
func (h *Handler) render(w http.ResponseWriter, templateName string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, templateName, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// redirect is a helper for redirects
func (h *Handler) redirect(w http.ResponseWriter, r *http.Request, path string) {
	http.Redirect(w, r, path, http.StatusSeeOther)
}
