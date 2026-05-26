package auth

import (
	"context"
	"net/http"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"
)

type contextKey string

const (
	UserContextKey    contextKey = "user"
	SessionContextKey contextKey = "session"
	SessionCookieName            = "session_id"
)

type AuthMiddleware struct {
	db             *db.DB
	sessionManager *SessionManager
}

func NewAuthMiddleware(database *db.DB, sm *SessionManager) *AuthMiddleware {
	return &AuthMiddleware{
		db:             database,
		sessionManager: sm,
	}
}

// RequireAuth middleware that redirects to login if not authenticated
func (am *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check for user in context (covers both regular sessions and super admin)
		user := GetUserFromContext(r.Context())
		if user == nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// LoadSession middleware that loads session into context (doesn't require auth)
func (am *AuthMiddleware) LoadSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(SessionCookieName)
		if err != nil || cookie.Value == "" {
			next.ServeHTTP(w, r)
			return
		}

		session, err := am.sessionManager.ValidateSession(cookie.Value)
		if err != nil || session == nil {
			// Clear invalid cookie
			http.SetCookie(w, &http.Cookie{
				Name:   SessionCookieName,
				Value:  "",
				Path:   "/",
				MaxAge: -1,
			})
			next.ServeHTTP(w, r)
			return
		}

		// Load user
		user, err := am.db.GetUser(session.UserID)
		if err != nil || user == nil {
			next.ServeHTTP(w, r)
			return
		}

		ctx := context.WithValue(r.Context(), SessionContextKey, session)
		ctx = context.WithValue(ctx, UserContextKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole middleware that checks user has required role
func (am *AuthMiddleware) RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := GetUserFromContext(r.Context())
			if user == nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			if !hasPermission(user.Role, role) {
				http.Error(w, "Forbidden", http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Helper functions
func GetUserFromContext(ctx context.Context) *models.User {
	user, _ := ctx.Value(UserContextKey).(*models.User)
	return user
}

func GetSessionFromContext(ctx context.Context) *models.Session {
	session, _ := ctx.Value(SessionContextKey).(*models.Session)
	return session
}

func hasPermission(userRole, requiredRole string) bool {
	roleHierarchy := map[string]int{
		models.RoleViewer: 1,
		models.RoleEditor: 2,
		models.RoleAdmin:  3,
	}
	return roleHierarchy[userRole] >= roleHierarchy[requiredRole]
}
