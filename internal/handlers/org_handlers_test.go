package handlers

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"go-github-tracker/internal/auth"
	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func setupOrgTestHandler(t *testing.T) (*OrgHandlers, *db.DB) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	funcMap := template.FuncMap{
		"split": strings.Split,
		"firstLine": func(s string) string {
			if idx := strings.Index(s, "\n"); idx != -1 {
				return s[:idx]
			}
			return s
		},
	}
	tmpl := template.Must(template.New("").Funcs(funcMap).ParseGlob(filepath.Join("/Users/kovaron/projects/git-env-visualizer/untitled/templates", "*.html")))
	handler := NewOrgHandlers(database, tmpl)
	return handler, database
}

func TestSettings_NotLoggedIn(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	req := httptest.NewRequest(http.MethodGet, "/settings", nil)
	w := httptest.NewRecorder()

	handler.Settings(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if location != "/login" {
		t.Errorf("expected redirect to /login, got %s", location)
	}
}

func TestSettings_NotAdmin(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create non-admin user
	user := &models.User{
		Username: "viewer",
		Role:     models.RoleViewer,
	}

	req := httptest.NewRequest(http.MethodGet, "/settings", nil)
	ctx := context.WithValue(req.Context(), auth.UserContextKey, user)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Settings(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}
}

func TestSettings_Admin_Success(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}
	database.CreateUser(adminUser)

	// Create another user to show in the list
	otherUser := &models.User{
		Username: "editor",
		Role:     models.RoleEditor,
	}
	database.CreateUser(otherUser)

	req := httptest.NewRequest(http.MethodGet, "/settings", nil)
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.Settings(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	body := w.Body.String()
	if !strings.Contains(body, "admin") {
		t.Error("expected response to contain admin username")
	}
	if !strings.Contains(body, "editor") {
		t.Error("expected response to contain editor username")
	}
}

func TestCreateUser_NotLoggedIn(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	form := url.Values{}
	form.Add("username", "newuser")
	form.Add("password", "password123")
	form.Add("role", "viewer")

	req := httptest.NewRequest(http.MethodPost, "/settings/users", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}
}

func TestCreateUser_NotAdmin(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create non-admin user
	user := &models.User{
		Username: "editor",
		Role:     models.RoleEditor,
	}

	form := url.Values{}
	form.Add("username", "newuser")
	form.Add("password", "password123")
	form.Add("role", "viewer")

	req := httptest.NewRequest(http.MethodPost, "/settings/users", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), auth.UserContextKey, user)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}
}

func TestCreateUser_Success(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}
	database.CreateUser(adminUser)

	form := url.Values{}
	form.Add("username", "newuser")
	form.Add("password", "password123")
	form.Add("role", "viewer")

	req := httptest.NewRequest(http.MethodPost, "/settings/users", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if !strings.Contains(location, "/settings?success=User+created") {
		t.Errorf("expected redirect to /settings with success, got %s", location)
	}

	// Verify user was created
	users, _ := database.ListUsers()
	if len(users) != 2 { // admin + newuser
		t.Errorf("expected 2 users, got %d", len(users))
	}

	// Find the new user
	var newUser *models.User
	for _, u := range users {
		if u.Username == "newuser" {
			newUser = u
			break
		}
	}

	if newUser == nil {
		t.Fatal("new user not found")
	}

	if newUser.Role != "viewer" {
		t.Errorf("expected role 'viewer', got '%s'", newUser.Role)
	}
}

func TestCreateUser_MissingFields(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}

	// Test missing username
	form := url.Values{}
	form.Add("password", "password123")
	form.Add("role", "viewer")

	req := httptest.NewRequest(http.MethodPost, "/settings/users", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if !strings.Contains(location, "error=Username") {
		t.Errorf("expected error about username, got %s", location)
	}
}

func TestCreateUser_ShortPassword(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}

	form := url.Values{}
	form.Add("username", "newuser")
	form.Add("password", "short") // Less than 8 characters
	form.Add("role", "viewer")

	req := httptest.NewRequest(http.MethodPost, "/settings/users", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.CreateUser(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if !strings.Contains(location, "error=") {
		t.Errorf("expected error about password, got %s", location)
	}
}

func TestDeleteUser_NotLoggedIn(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	req := httptest.NewRequest(http.MethodPost, "/settings/users/1/delete", nil)
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}
}

func TestDeleteUser_NotAdmin(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create non-admin user
	user := &models.User{
		Username: "editor",
		Role:     models.RoleEditor,
	}

	req := httptest.NewRequest(http.MethodPost, "/settings/users/1/delete", nil)
	ctx := context.WithValue(req.Context(), auth.UserContextKey, user)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected status 403, got %d", w.Code)
	}
}

func TestDeleteUser_Success(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}
	database.CreateUser(adminUser)

	// Create user to delete
	targetUser := &models.User{
		Username: "todelete",
		Role:     models.RoleViewer,
	}
	database.CreateUser(targetUser)

	// Verify 2 users exist
	users, _ := database.ListUsers()
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}

	req := httptest.NewRequest(http.MethodPost, "/settings/users/"+strconv.FormatInt(targetUser.ID, 10)+"/delete", nil)
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if !strings.Contains(location, "/settings?success=User+deleted") {
		t.Errorf("expected redirect to /settings with success, got %s", location)
	}

	// Verify user was deleted
	users, _ = database.ListUsers()
	if len(users) != 1 {
		t.Errorf("expected 1 user after delete, got %d", len(users))
	}
}

func TestDeleteUser_CannotDeleteSelf(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}
	database.CreateUser(adminUser)

	req := httptest.NewRequest(http.MethodPost, "/settings/users/"+strconv.FormatInt(adminUser.ID, 10)+"/delete", nil)
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusSeeOther {
		t.Errorf("expected status 303, got %d", w.Code)
	}

	location := w.Header().Get("Location")
	if !strings.Contains(location, "error=Cannot+delete+yourself") {
		t.Errorf("expected error about deleting self, got %s", location)
	}

	// Verify user was NOT deleted
	users, _ := database.ListUsers()
	if len(users) != 1 {
		t.Errorf("expected 1 user, got %d", len(users))
	}
}

func TestDeleteUser_InvalidID(t *testing.T) {
	handler, database := setupOrgTestHandler(t)
	defer database.Close()

	// Create admin user
	adminUser := &models.User{
		Username: "admin",
		Role:     models.RoleAdmin,
	}

	req := httptest.NewRequest(http.MethodPost, "/settings/users/invalid/delete", nil)
	ctx := context.WithValue(req.Context(), auth.UserContextKey, adminUser)
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.DeleteUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", w.Code)
	}
}
