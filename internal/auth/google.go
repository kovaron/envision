package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	"go-github-tracker/internal/db"
	"go-github-tracker/internal/models"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	GoogleStateCookieName = "oauth_state"
	GoogleUserInfoURL     = "https://www.googleapis.com/oauth2/v2/userinfo"
)

type GoogleAuthHandler struct {
	db             *db.DB
	sessionManager *SessionManager
	config         *oauth2.Config
}

type GoogleUserInfo struct {
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

// NewGoogleAuthHandler creates a new Google OAuth handler
// Returns nil if Google OAuth is not configured
func NewGoogleAuthHandler(database *db.DB, sm *SessionManager, baseURL string) *GoogleAuthHandler {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")

	if clientID == "" || clientSecret == "" {
		return nil
	}

	redirectURL := baseURL + "/auth/google/callback"

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Scopes:       []string{"openid", "email", "profile"},
		Endpoint:     google.Endpoint,
	}

	return &GoogleAuthHandler{
		db:             database,
		sessionManager: sm,
		config:         config,
	}
}

// IsConfigured returns true if Google OAuth is configured
func (g *GoogleAuthHandler) IsConfigured() bool {
	return g != nil && g.config != nil
}

// generateState creates a random state token for CSRF protection
func generateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// Redirect redirects user to Google OAuth consent screen
func (g *GoogleAuthHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	state, err := generateState()
	if err != nil {
		http.Redirect(w, r, "/login?error=Failed+to+generate+state", http.StatusSeeOther)
		return
	}

	// Store state in cookie
	http.SetCookie(w, &http.Cookie{
		Name:     GoogleStateCookieName,
		Value:    state,
		Path:     "/",
		MaxAge:   600, // 10 minutes
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	url := g.config.AuthCodeURL(state, oauth2.AccessTypeOffline)
	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// Callback handles Google OAuth callback
func (g *GoogleAuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	// Verify state
	stateCookie, err := r.Cookie(GoogleStateCookieName)
	if err != nil || stateCookie.Value == "" {
		http.Redirect(w, r, "/login?error=Invalid+state", http.StatusSeeOther)
		return
	}

	state := r.URL.Query().Get("state")
	if state != stateCookie.Value {
		http.Redirect(w, r, "/login?error=State+mismatch", http.StatusSeeOther)
		return
	}

	// Clear state cookie
	http.SetCookie(w, &http.Cookie{
		Name:   GoogleStateCookieName,
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	// Check for error from Google
	if errMsg := r.URL.Query().Get("error"); errMsg != "" {
		http.Redirect(w, r, "/login?error=Google+authentication+failed", http.StatusSeeOther)
		return
	}

	// Exchange code for token
	code := r.URL.Query().Get("code")
	token, err := g.config.Exchange(context.Background(), code)
	if err != nil {
		http.Redirect(w, r, "/login?error=Failed+to+exchange+code", http.StatusSeeOther)
		return
	}

	// Get user info from Google
	userInfo, err := g.getUserInfo(token)
	if err != nil {
		http.Redirect(w, r, "/login?error=Failed+to+get+user+info", http.StatusSeeOther)
		return
	}

	if !userInfo.VerifiedEmail {
		http.Redirect(w, r, "/login?error=Email+not+verified", http.StatusSeeOther)
		return
	}

	// Find or create user
	user, err := g.findOrCreateUser(userInfo)
	if err != nil {
		http.Redirect(w, r, "/login?error="+strings.ReplaceAll(err.Error(), " ", "+"), http.StatusSeeOther)
		return
	}

	// Create session
	session, err := g.sessionManager.CreateSession(user.ID)
	if err != nil {
		http.Redirect(w, r, "/login?error=Session+error", http.StatusSeeOther)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    session.ID,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (g *GoogleAuthHandler) getUserInfo(token *oauth2.Token) (*GoogleUserInfo, error) {
	client := g.config.Client(context.Background(), token)
	resp, err := client.Get(GoogleUserInfoURL)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	var userInfo GoogleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	return &userInfo, nil
}

func (g *GoogleAuthHandler) findOrCreateUser(info *GoogleUserInfo) (*models.User, error) {
	email := strings.ToLower(info.Email)

	// Check if user exists by email
	user, err := g.db.GetUserByEmail(email)
	if err != nil {
		return nil, fmt.Errorf("Database error")
	}

	if user != nil {
		return user, nil
	}

	// Auto-create new users as viewers (single-tenant mode)
	newUser := &models.User{
		Username:     email,
		PasswordHash: "", // No password for Google OAuth users
		Email:        &email,
		Role:         models.RoleViewer,
	}
	if err := g.db.CreateUser(newUser); err != nil {
		return nil, fmt.Errorf("Failed to create user")
	}
	return newUser, nil
}
