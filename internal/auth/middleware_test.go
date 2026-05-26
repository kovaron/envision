package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

func setupTestDB(t *testing.T) (*db.DB, *models.User) {
	database, err := db.NewInMemory()
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}
	if err := database.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	user := &models.User{
		Username:     "testuser",
		PasswordHash: "hashed",
		Role:         models.RoleAdmin,
	}
	if err := database.CreateUser(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	return database, user
}

func TestLoadSessionNoCookie(t *testing.T) {
	database, _ := setupTestDB(t)
	defer database.Close()

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	// Create a test handler that checks context
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session := GetSessionFromContext(r.Context())
		user := GetUserFromContext(r.Context())

		if session != nil {
			t.Error("expected nil session when no cookie present")
		}
		if user != nil {
			t.Error("expected nil user when no cookie present")
		}
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with LoadSession middleware
	wrapped := am.LoadSession(handler)

	req := httptest.NewRequest("GET", "/", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestLoadSessionValidSession(t *testing.T) {
	database, user := setupTestDB(t)
	defer database.Close()

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	// Create a valid session
	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Create a test handler that checks context
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxSession := GetSessionFromContext(r.Context())
		ctxUser := GetUserFromContext(r.Context())

		if ctxSession == nil {
			t.Error("expected session in context")
		} else if ctxSession.ID != session.ID {
			t.Errorf("expected session ID %s, got %s", session.ID, ctxSession.ID)
		}

		if ctxUser == nil {
			t.Error("expected user in context")
		} else if ctxUser.ID != user.ID {
			t.Errorf("expected user ID %d, got %d", user.ID, ctxUser.ID)
		}
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with LoadSession middleware
	wrapped := am.LoadSession(handler)

	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: session.ID,
	})
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestLoadSessionExpiredSession(t *testing.T) {
	database, user := setupTestDB(t)
	defer database.Close()

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	// Create an expired session directly in DB
	expiredSession := &models.Session{
		ID:        "expired-token",
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(-1 * time.Hour),
	}
	if err := database.CreateSession(expiredSession); err != nil {
		t.Fatalf("failed to create expired session: %v", err)
	}

	// Create a test handler that checks context
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		session := GetSessionFromContext(r.Context())
		user := GetUserFromContext(r.Context())

		if session != nil {
			t.Error("expected nil session for expired session")
		}
		if user != nil {
			t.Error("expected nil user for expired session")
		}
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with LoadSession middleware
	wrapped := am.LoadSession(handler)

	req := httptest.NewRequest("GET", "/", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: expiredSession.ID,
	})
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	// Check that the invalid cookie was cleared
	cookies := rr.Result().Cookies()
	found := false
	for _, cookie := range cookies {
		if cookie.Name == SessionCookieName {
			found = true
			if cookie.MaxAge != -1 {
				t.Errorf("expected cookie MaxAge -1, got %d", cookie.MaxAge)
			}
		}
	}
	if !found {
		t.Error("expected session cookie to be cleared")
	}
}

func TestRequireAuthWithSession(t *testing.T) {
	database, user := setupTestDB(t)
	defer database.Close()

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	// Create a valid session
	session, err := sm.CreateSession(user.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Create a test handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with both LoadSession and RequireAuth
	wrapped := am.LoadSession(am.RequireAuth(handler))

	req := httptest.NewRequest("GET", "/protected", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: session.ID,
	})
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}
}

func TestRequireAuthWithoutSession(t *testing.T) {
	database, _ := setupTestDB(t)
	defer database.Close()

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	// Create a test handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with both LoadSession and RequireAuth
	wrapped := am.LoadSession(am.RequireAuth(handler))

	req := httptest.NewRequest("GET", "/protected", nil)
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	// Should redirect to login
	if rr.Code != http.StatusSeeOther {
		t.Errorf("expected status 303 (See Other), got %d", rr.Code)
	}

	location := rr.Header().Get("Location")
	if location != "/login" {
		t.Errorf("expected redirect to /login, got %s", location)
	}
}

func TestRequireRoleAdmin(t *testing.T) {
	database, _ := setupTestDB(t)
	defer database.Close()

	// Create users with different roles
	adminUser := &models.User{
		Username:     "roletest_admin",
		PasswordHash: "hashed",
		Role:         models.RoleAdmin,
	}
	database.CreateUser(adminUser)

	editorUser := &models.User{
		Username:     "roletest_editor",
		PasswordHash: "hashed",
		Role:         models.RoleEditor,
	}
	database.CreateUser(editorUser)

	viewerUser := &models.User{
		Username:     "roletest_viewer",
		PasswordHash: "hashed",
		Role:         models.RoleViewer,
	}
	database.CreateUser(viewerUser)

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	tests := []struct {
		name           string
		user           *models.User
		requiredRole   string
		expectedStatus int
	}{
		{
			name:           "admin accessing admin endpoint",
			user:           adminUser,
			requiredRole:   models.RoleAdmin,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "editor accessing admin endpoint",
			user:           editorUser,
			requiredRole:   models.RoleAdmin,
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "viewer accessing admin endpoint",
			user:           viewerUser,
			requiredRole:   models.RoleAdmin,
			expectedStatus: http.StatusForbidden,
		},
		{
			name:           "admin accessing editor endpoint",
			user:           adminUser,
			requiredRole:   models.RoleEditor,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "editor accessing editor endpoint",
			user:           editorUser,
			requiredRole:   models.RoleEditor,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "viewer accessing editor endpoint",
			user:           viewerUser,
			requiredRole:   models.RoleEditor,
			expectedStatus: http.StatusForbidden,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create session for user
			session, err := sm.CreateSession(tt.user.ID)
			if err != nil {
				t.Fatalf("failed to create session: %v", err)
			}

			// Create test handler
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			// Wrap with LoadSession, RequireAuth, and RequireRole
			wrapped := am.LoadSession(am.RequireAuth(am.RequireRole(tt.requiredRole)(handler)))

			req := httptest.NewRequest("GET", "/admin", nil)
			req.AddCookie(&http.Cookie{
				Name:  SessionCookieName,
				Value: session.ID,
			})
			rr := httptest.NewRecorder()

			wrapped.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}

func TestRequireRoleInsufficientPermission(t *testing.T) {
	database, _ := setupTestDB(t)
	defer database.Close()

	// Create a viewer user
	viewer := &models.User{
		Username:     "viewer",
		PasswordHash: "hashed",
		Role:         models.RoleViewer,
	}
	database.CreateUser(viewer)

	sm := NewSessionManager(database)
	am := NewAuthMiddleware(database, sm)

	// Create session for viewer
	session, err := sm.CreateSession(viewer.ID)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Create test handler
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Wrap with RequireRole for editor (viewer should be denied)
	wrapped := am.LoadSession(am.RequireAuth(am.RequireRole(models.RoleEditor)(handler)))

	req := httptest.NewRequest("GET", "/editor-only", nil)
	req.AddCookie(&http.Cookie{
		Name:  SessionCookieName,
		Value: session.ID,
	})
	rr := httptest.NewRecorder()

	wrapped.ServeHTTP(rr, req)

	if rr.Code != http.StatusForbidden {
		t.Errorf("expected status 403 (Forbidden), got %d", rr.Code)
	}
}
