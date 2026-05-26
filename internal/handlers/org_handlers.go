package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"strings"

	"go-github-tracker/internal/auth"
	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

type OrgHandlers struct {
	db        *db.DB
	templates *template.Template
}

func NewOrgHandlers(database *db.DB, templates *template.Template) *OrgHandlers {
	return &OrgHandlers{
		db:        database,
		templates: templates,
	}
}

type SettingsData struct {
	Users   []*models.User
	User    *models.User
	Error   string
	Success string
}

// Settings shows user management settings (admin only)
func (h *OrgHandlers) Settings(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Check permissions: must be admin
	if user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	users, _ := h.db.ListUsers()

	data := SettingsData{
		Users:   users,
		User:    user,
		Error:   r.URL.Query().Get("error"),
		Success: r.URL.Query().Get("success"),
	}

	h.templates.ExecuteTemplate(w, "org_settings.html", data)
}

// CreateUser handles POST /settings/users
func (h *OrgHandlers) CreateUser(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())

	if user == nil || user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")
	role := r.FormValue("role")

	// Validate role
	if role != models.RoleViewer && role != models.RoleEditor && role != models.RoleAdmin {
		role = models.RoleViewer
	}

	redirectBase := "/settings"

	if username == "" || password == "" {
		http.Redirect(w, r, redirectBase+"?error=Username+and+password+required", http.StatusSeeOther)
		return
	}

	if err := auth.ValidatePassword(password); err != nil {
		http.Redirect(w, r, redirectBase+"?error="+err.Error(), http.StatusSeeOther)
		return
	}

	hash, _ := auth.HashPassword(password)
	newUser := &models.User{
		Username:     username,
		PasswordHash: hash,
		Role:         role,
	}

	if err := h.db.CreateUser(newUser); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			http.Redirect(w, r, redirectBase+"?error=Username+already+exists", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, redirectBase+"?error=Failed+to+create+user", http.StatusSeeOther)
		}
		return
	}

	http.Redirect(w, r, redirectBase+"?success=User+created", http.StatusSeeOther)
}

// DeleteUser handles POST /settings/users/{id}/delete
func (h *OrgHandlers) DeleteUser(w http.ResponseWriter, r *http.Request) {
	user := auth.GetUserFromContext(r.Context())

	if user == nil || user.Role != models.RoleAdmin {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}

	// Extract user ID from path
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 3 {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	targetID, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	redirectBase := "/settings"

	// Don't allow deleting yourself
	if targetID == user.ID {
		http.Redirect(w, r, redirectBase+"?error=Cannot+delete+yourself", http.StatusSeeOther)
		return
	}

	h.db.DeleteUser(targetID)
	http.Redirect(w, r, redirectBase+"?success=User+deleted", http.StatusSeeOther)
}
