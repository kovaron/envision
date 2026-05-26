package handlers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"

	"go-github-tracker/internal/auth"
	"go-github-tracker/internal/crypto"
	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
	"go-github-tracker/internal/providers"
)

type IntegrationHandlers struct {
	db              *db.DB
	templates       *template.Template
	encryptor       *crypto.TokenEncryptor
	providerManager *providers.ProviderManager
}

func NewIntegrationHandlers(database *db.DB, templates *template.Template, encryptor *crypto.TokenEncryptor, pm *providers.ProviderManager) *IntegrationHandlers {
	return &IntegrationHandlers{
		db:              database,
		templates:       templates,
		encryptor:       encryptor,
		providerManager: pm,
	}
}

type IntegrationsData struct {
	Integrations  []models.Integration
	User          *models.User
	Error         string
	Success       string
	ProviderTypes []ProviderTypeInfo
}

type ProviderTypeInfo struct {
	Type        string
	DisplayName string
	Configured  bool
}

// List shows all integrations (admin only)
func (h *IntegrationHandlers) List(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Check permissions: must be admin
	if user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden - Admin access required", http.StatusForbidden)
		return
	}

	integrations, _ := h.db.ListIntegrations()

	// Build provider type info with configured status
	providerTypes := []ProviderTypeInfo{
		{Type: models.ProviderGitHub, DisplayName: "GitHub", Configured: false},
		{Type: models.ProviderGitLab, DisplayName: "GitLab", Configured: false},
		{Type: models.ProviderJira, DisplayName: "Jira", Configured: false},
	}

	for i := range providerTypes {
		for _, integration := range integrations {
			if integration.ProviderType == providerTypes[i].Type && integration.IsActive {
				providerTypes[i].Configured = true
				break
			}
		}
	}

	data := IntegrationsData{
		Integrations:  integrations,
		User:          user,
		Error:         r.URL.Query().Get("error"),
		Success:       r.URL.Query().Get("success"),
		ProviderTypes: providerTypes,
	}

	h.templates.ExecuteTemplate(w, "integrations.html", data)
}

// Create handles POST /settings/integrations
func (h *IntegrationHandlers) Create(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())

	if user == nil || user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	redirectBase := "/settings/integrations"

	if h.encryptor == nil {
		http.Redirect(w, r, redirectBase+"?error=Encryption+not+configured.+Set+ENCRYPTION_KEY+environment+variable", http.StatusSeeOther)
		return
	}

	r.ParseForm()
	providerType := r.FormValue("provider_type")
	name := r.FormValue("name")
	baseURL := r.FormValue("base_url")
	token := r.FormValue("token")

	if providerType == "" || token == "" {
		http.Redirect(w, r, redirectBase+"?error=Provider+type+and+token+are+required", http.StatusSeeOther)
		return
	}

	// Validate provider type
	validTypes := map[string]bool{
		models.ProviderGitHub: true,
		models.ProviderGitLab: true,
		models.ProviderJira:   true,
	}
	if !validTypes[providerType] {
		http.Redirect(w, r, redirectBase+"?error=Invalid+provider+type", http.StatusSeeOther)
		return
	}

	if name == "" {
		name = strings.Title(providerType)
	}

	// Set default base URLs for cloud providers when not specified
	if baseURL == "" {
		switch providerType {
		case models.ProviderGitHub:
			baseURL = "https://github.com"
		case models.ProviderGitLab:
			baseURL = "https://gitlab.com"
		case models.ProviderJira:
			// Jira Cloud requires custom URL
			baseURL = ""
		}
	}

	integration := &models.Integration{
		ProviderType: providerType,
		Name:         name,
		BaseURL:      baseURL,
		IsActive:     true,
	}

	if err := h.db.CreateIntegration(integration, token, h.encryptor); err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			http.Redirect(w, r, redirectBase+"?error=Integration+for+this+provider+already+exists", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, redirectBase+"?error=Failed+to+create+integration", http.StatusSeeOther)
		}
		return
	}

	// Reload provider into manager
	if h.providerManager != nil && h.encryptor != nil {
		h.reloadProviders()
	}

	http.Redirect(w, r, redirectBase+"?success=Integration+created", http.StatusSeeOther)
}

// Update handles POST /settings/integrations/{id}
func (h *IntegrationHandlers) Update(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())

	if user == nil || user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Extract integration ID from path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	integrationID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.Error(w, "Invalid integration ID", http.StatusBadRequest)
		return
	}

	integration, err := h.db.GetIntegration(integrationID)
	if err != nil || integration == nil {
		http.Redirect(w, r, "/settings/integrations?error=Integration+not+found", http.StatusSeeOther)
		return
	}

	redirectBase := "/settings/integrations"

	r.ParseForm()
	integration.Name = r.FormValue("name")
	integration.BaseURL = r.FormValue("base_url")
	integration.IsActive = r.FormValue("is_active") == "on"

	// Only update token if provided
	var tokenPtr *string
	if token := r.FormValue("token"); token != "" {
		tokenPtr = &token
	}

	if err := h.db.UpdateIntegration(integration, tokenPtr, h.encryptor); err != nil {
		http.Redirect(w, r, redirectBase+"?error=Failed+to+update+integration", http.StatusSeeOther)
		return
	}

	// Reload providers
	if h.providerManager != nil {
		h.reloadProviders()
	}

	http.Redirect(w, r, redirectBase+"?success=Integration+updated", http.StatusSeeOther)
}

// Delete handles POST /settings/integrations/{id}/delete
func (h *IntegrationHandlers) Delete(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())

	if user == nil || user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Extract integration ID from path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	integrationID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.Error(w, "Invalid integration ID", http.StatusBadRequest)
		return
	}

	integration, err := h.db.GetIntegration(integrationID)
	if err != nil || integration == nil {
		http.Redirect(w, r, "/settings/integrations?error=Integration+not+found", http.StatusSeeOther)
		return
	}

	redirectBase := "/settings/integrations"

	if err := h.db.DeleteIntegration(integrationID); err != nil {
		http.Redirect(w, r, redirectBase+"?error=Failed+to+delete+integration", http.StatusSeeOther)
		return
	}

	// Reload providers
	if h.providerManager != nil {
		h.reloadProviders()
	}

	http.Redirect(w, r, redirectBase+"?success=Integration+deleted", http.StatusSeeOther)
}

// reloadProviders reloads all active integrations into the provider manager
func (h *IntegrationHandlers) reloadProviders() {
	if h.providerManager == nil {
		log.Println("reloadProviders: providerManager is nil")
		return
	}
	if h.encryptor == nil {
		log.Println("reloadProviders: encryptor is nil")
		return
	}

	h.providerManager.Clear()
	log.Println("reloadProviders: cleared providers, loading integrations")

	integrations, err := h.db.ListIntegrations()
	if err != nil {
		log.Printf("reloadProviders: error getting integrations: %v", err)
		return
	}
	log.Printf("reloadProviders: found %d integrations", len(integrations))

	for _, integration := range integrations {
		if !integration.IsActive {
			continue
		}

		token, err := h.db.DecryptToken(&integration, h.encryptor)
		if err != nil {
			continue
		}

		h.providerManager.LoadFromIntegration(integration.ProviderType, token, integration.BaseURL)
	}
}

// ReloadProviders is a public method to reload providers (called from main.go)
func (h *IntegrationHandlers) ReloadProviders() {
	h.reloadProviders()
}
