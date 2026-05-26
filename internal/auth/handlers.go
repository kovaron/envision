package auth

import (
	"html/template"
	"log"
	"net/http"
	"os"

	"go-github-tracker/internal/db"
)

type AuthHandlers struct {
	db             *db.DB
	sessionManager *SessionManager
	templates      *template.Template
}

func NewAuthHandlers(database *db.DB, sm *SessionManager) *AuthHandlers {
	return &AuthHandlers{
		db:             database,
		sessionManager: sm,
	}
}

func (ah *AuthHandlers) SetTemplates(t *template.Template) {
	ah.templates = t
}

func (ah *AuthHandlers) LoginPage(w http.ResponseWriter, r *http.Request) {
	if GetSessionFromContext(r.Context()) != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	googleEnabled := os.Getenv("GOOGLE_CLIENT_ID") != "" && os.Getenv("GOOGLE_CLIENT_SECRET") != ""

	data := map[string]interface{}{
		"Error":         r.URL.Query().Get("error"),
		"GoogleEnabled": googleEnabled,
	}
	if ah.templates != nil {
		ah.templates.ExecuteTemplate(w, "login.html", data)
	} else {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<form method="POST"><input name="username"><input name="password" type="password"><button>Login</button></form>`))
	}
}

func (ah *AuthHandlers) Login(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	username := r.FormValue("username")
	password := r.FormValue("password")

	log.Printf("[AUTH] Login attempt for user: '%s'", username)

	if username == "" || password == "" {
		log.Printf("[AUTH] Login failed: empty username or password")
		http.Redirect(w, r, "/login?error=Username+and+password+required", http.StatusSeeOther)
		return
	}

	// Regular user login
	user, err := ah.db.GetUserByUsername(username)
	if err != nil {
		log.Printf("[AUTH] Login failed for '%s': database error: %v", username, err)
		http.Redirect(w, r, "/login?error=Invalid+credentials", http.StatusSeeOther)
		return
	}
	if user == nil {
		log.Printf("[AUTH] Login failed for '%s': user not found", username)
		http.Redirect(w, r, "/login?error=Invalid+credentials", http.StatusSeeOther)
		return
	}
	if !CheckPassword(password, user.PasswordHash) {
		log.Printf("[AUTH] Login failed for '%s': invalid password", username)
		http.Redirect(w, r, "/login?error=Invalid+credentials", http.StatusSeeOther)
		return
	}

	session, err := ah.sessionManager.CreateSession(user.ID)
	if err != nil {
		log.Printf("[AUTH] Session creation failed for '%s': %v", username, err)
		http.Redirect(w, r, "/login?error=Session+error", http.StatusSeeOther)
		return
	}

	log.Printf("[AUTH] Login successful for user '%s' (ID: %d, Role: %s)", username, user.ID, user.Role)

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

func (ah *AuthHandlers) Logout(w http.ResponseWriter, r *http.Request) {
	// Check for regular session
	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		ah.sessionManager.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
