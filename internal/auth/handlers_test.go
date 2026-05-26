package auth

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func TestLoginPageRendersForm(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	sm := NewSessionManager(database)
	handlers := NewAuthHandlers(database, sm)

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	rec := httptest.NewRecorder()

	handlers.LoginPage(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()
	if !strings.Contains(body, "<form") {
		t.Error("expected form in response")
	}
	if !strings.Contains(body, `name="username"`) {
		t.Error("expected username input in form")
	}
	if !strings.Contains(body, `name="password"`) {
		t.Error("expected password input in form")
	}
	if !strings.Contains(body, `type="password"`) {
		t.Error("expected password input type")
	}
}

func TestLoginPageRedirectsIfLoggedIn(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	hash, _ := HashPassword("password123")
	user := &models.User{Username: "testuser", PasswordHash: hash, Role: models.RoleAdmin}
	if err := database.CreateUser(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	sm := NewSessionManager(database)
	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	handlers := NewAuthHandlers(database, sm)
	am := NewAuthMiddleware(database, sm)

	// Create request with session cookie
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: session.ID,
	})
	rec := httptest.NewRecorder()

	// Wrap handler with LoadSession middleware
	handler := am.LoadSession(http.HandlerFunc(handlers.LoginPage))
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Errorf("expected redirect status 303, got %d", rec.Code)
	}

	location := rec.Header().Get("Location")
	if location != "/" {
		t.Errorf("expected redirect to '/', got '%s'", location)
	}
}

func TestLoginSuccess(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	user := &models.User{
		Username:     "testuser",
		PasswordHash: hash,
		Role:         models.RoleAdmin,
	}
	if err := database.CreateUser(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	sm := NewSessionManager(database)
	handlers := NewAuthHandlers(database, sm)

	// Create login request
	form := url.Values{}
	form.Add("username", "testuser")
	form.Add("password", "password123")

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	handlers.Login(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Errorf("expected redirect status 303, got %d", rec.Code)
	}

	location := rec.Header().Get("Location")
	if location != "/" {
		t.Errorf("expected redirect to '/', got '%s'", location)
	}

	// Check session cookie is set
	cookies := rec.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == SessionCookieName && c.Value != "" {
			found = true
			if c.HttpOnly != true {
				t.Error("expected HttpOnly cookie")
			}
			if c.Path != "/" {
				t.Errorf("expected Path '/', got '%s'", c.Path)
			}
			break
		}
	}
	if !found {
		t.Error("expected session cookie to be set")
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	hash, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	user := &models.User{
		Username:     "testuser",
		PasswordHash: hash,
		Role:         models.RoleAdmin,
	}
	if err := database.CreateUser(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	sm := NewSessionManager(database)
	handlers := NewAuthHandlers(database, sm)

	testCases := []struct {
		name     string
		username string
		password string
		errMsg   string
	}{
		{
			name:     "wrong password",
			username: "testuser",
			password: "wrongpassword",
			errMsg:   "Invalid+credentials",
		},
		{
			name:     "wrong username",
			username: "wronguser",
			password: "password123",
			errMsg:   "Invalid+credentials",
		},
		{
			name:     "empty username",
			username: "",
			password: "password123",
			errMsg:   "Username+and+password+required",
		},
		{
			name:     "empty password",
			username: "testuser",
			password: "",
			errMsg:   "Username+and+password+required",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			form := url.Values{}
			form.Add("username", tc.username)
			form.Add("password", tc.password)

			req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rec := httptest.NewRecorder()

			handlers.Login(rec, req)

			if rec.Code != http.StatusSeeOther {
				t.Errorf("expected redirect status 303, got %d", rec.Code)
			}

			location := rec.Header().Get("Location")
			if !strings.Contains(location, "/login") {
				t.Errorf("expected redirect to /login, got '%s'", location)
			}
			if !strings.Contains(location, tc.errMsg) {
				t.Errorf("expected error message '%s' in redirect, got '%s'", tc.errMsg, location)
			}

			// Verify no session cookie is set
			cookies := rec.Result().Cookies()
			for _, c := range cookies {
				if c.Name == SessionCookieName && c.Value != "" {
					t.Error("expected no session cookie to be set on failed login")
				}
			}
		})
	}
}

func TestLogout(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	hash, _ := HashPassword("password123")
	user := &models.User{Username: "testuser", PasswordHash: hash, Role: models.RoleAdmin}
	if err := database.CreateUser(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	sm := NewSessionManager(database)
	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	handlers := NewAuthHandlers(database, sm)

	// Create logout request with session cookie
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: session.ID,
	})
	rec := httptest.NewRecorder()

	handlers.Logout(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Errorf("expected redirect status 303, got %d", rec.Code)
	}

	location := rec.Header().Get("Location")
	if location != "/login" {
		t.Errorf("expected redirect to '/login', got '%s'", location)
	}

	// Check session cookie is cleared
	cookies := rec.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == SessionCookieName {
			found = true
			if c.Value != "" {
				t.Errorf("expected empty cookie value, got '%s'", c.Value)
			}
			if c.MaxAge != -1 {
				t.Errorf("expected MaxAge -1, got %d", c.MaxAge)
			}
			break
		}
	}
	if !found {
		t.Error("expected session cookie to be cleared")
	}

	// Verify session is deleted from database
	deletedSession, err := sm.ValidateSession(session.ID)
	if err != nil {
		t.Errorf("unexpected error validating deleted session: %v", err)
	}
	if deletedSession != nil {
		t.Error("expected session to be deleted from database")
	}
}

func TestLogoutWithoutSession(t *testing.T) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	defer database.Close()
	database.Migrate()

	sm := NewSessionManager(database)
	handlers := NewAuthHandlers(database, sm)

	// Create logout request without session cookie
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	rec := httptest.NewRecorder()

	handlers.Logout(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Errorf("expected redirect status 303, got %d", rec.Code)
	}

	location := rec.Header().Get("Location")
	if location != "/login" {
		t.Errorf("expected redirect to '/login', got '%s'", location)
	}

	// Check session cookie is still cleared (even though there was none)
	cookies := rec.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == SessionCookieName {
			found = true
			if c.MaxAge != -1 {
				t.Errorf("expected MaxAge -1, got %d", c.MaxAge)
			}
			break
		}
	}
	if !found {
		t.Error("expected session cookie to be cleared")
	}
}
