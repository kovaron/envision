package main

import (
	"context"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"go-github-tracker/internal/auth"
	"go-github-tracker/internal/config"
	"go-github-tracker/internal/crypto"
	"go-github-tracker/internal/db"
	"go-github-tracker/internal/handlers"
	"go-github-tracker/internal/issues"
	"go-github-tracker/internal/providers"
	"go-github-tracker/internal/services"
)

func main() {
	// Load configuration
	configPath := os.Getenv("ENVISION_CONFIG")
	if configPath == "" {
		// Try default locations
		for _, path := range []string{"envision.yaml", "config/envision.yaml", "/etc/envision/envision.yaml"} {
			if _, err := os.Stat(path); err == nil {
				configPath = path
				break
			}
		}
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	if configPath != "" {
		log.Printf("Loaded configuration from %s", configPath)
	} else {
		log.Println("Using default configuration (no config file found)")
	}

	// Initialize database
	database, err := db.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize provider manager
	providerManager := providers.NewProviderManager()

	// Initialize token encryptor (optional - for database-stored tokens)
	var tokenEncryptor *crypto.TokenEncryptor
	if cfg.Security.EncryptionKey != "" {
		var err error
		tokenEncryptor, err = crypto.NewTokenEncryptorWithKey(cfg.Security.EncryptionKey)
		if err != nil {
			log.Printf("Warning: Failed to initialize token encryptor: %v", err)
		} else {
			log.Println("Token encryption enabled")
		}
	} else {
		log.Println("Token encryption not configured (set encryption_key in config)")
	}

	// Register providers from config (fallback for no DB integrations)
	if cfg.Providers.GitHub.Token != "" {
		providerManager.Register(providers.NewGitHub(cfg.Providers.GitHub.Token))
		log.Println("GitHub provider registered (from config)")
	}
	if cfg.Providers.GitLab.Enabled && cfg.Providers.GitLab.Token != "" {
		if provider, err := providers.NewGitLab(cfg.Providers.GitLab.Token, cfg.Providers.GitLab.URL); err == nil {
			providerManager.Register(provider)
			log.Println("GitLab provider registered (from config)")
		}
	}

	// Load providers from database integrations (if encryption is configured)
	if tokenEncryptor != nil {
		integrations, err := database.ListIntegrations()
		if err != nil {
			log.Printf("Warning: Failed to load integrations from DB: %v", err)
		} else {
			for _, integration := range integrations {
				if !integration.IsActive {
					continue
				}
				token, err := database.DecryptToken(&integration, tokenEncryptor)
				if err != nil {
					log.Printf("Warning: Failed to decrypt token for integration %s: %v", integration.Name, err)
					continue
				}
				if err := providerManager.LoadFromIntegration(integration.ProviderType, token, integration.BaseURL); err != nil {
					log.Printf("Warning: Failed to load provider %s: %v", integration.ProviderType, err)
				}
			}
		}
	}

	// Initialize issue matcher
	issueMatcher := issues.NewMatcher(database)

	// Initialize fetchers
	commitFetcher := services.NewCommitFetcher(database, providerManager, issueMatcher)
	tagFetcher := services.NewTagFetcher(database, providerManager)

	// Parse templates with custom functions
	funcMap := template.FuncMap{
		"split": strings.Split,
		"firstLine": func(s string) string {
			if idx := strings.Index(s, "\n"); idx != -1 {
				return s[:idx]
			}
			return s
		},
	}
	templates := template.Must(template.New("").Funcs(funcMap).ParseGlob(filepath.Join("templates", "*.html")))

	// Check if auth is enabled (default: true)
	authEnabled := cfg.Auth.Password.Enabled || cfg.IsGoogleAuthEnabled()

	// Get port from config
	port := fmt.Sprintf("%d", cfg.Server.Port)

	// Create auth components
	sessionManager := auth.NewSessionManager(database)
	authMiddleware := auth.NewAuthMiddleware(database, sessionManager)
	authHandlers := auth.NewAuthHandlers(database, sessionManager)
	authHandlers.SetTemplates(templates)

	// Create Google OAuth handler (nil if not configured)
	googleHandler := auth.NewGoogleAuthHandler(database, sessionManager, cfg.Server.BaseURL)

	// Create handler
	handler := handlers.NewHandler(database, "templates")
	handler.SetCommitFetcher(commitFetcher)
	handler.SetTagFetcher(tagFetcher)
	handler.SetProviderManager(providerManager)
	handler.SetIssueMatcher(issueMatcher)

	// Get polling interval from config
	pollInterval, err := cfg.GetPollingDuration()
	if err != nil {
		log.Printf("Invalid polling interval '%s', using default 5m: %v", cfg.Polling.Interval, err)
		pollInterval = 5 * time.Minute
	}

	// Create version fetcher, deployment detector, and poller
	fetcher := services.NewVersionFetcher()
	detector := services.NewDeploymentDetector(database, fetcher)
	poller := services.NewPoller(database, detector, pollInterval)

	// Start the poller if enabled
	if cfg.Polling.Enabled {
		poller.Start()
		log.Printf("Started poller with interval: %s", pollInterval)
	} else {
		log.Println("Background polling disabled")
	}

	// Set up HTTP routes

	// Define protected wrapper function (LoadSession + RequireAuth)
	var protected func(http.Handler) http.Handler
	if authEnabled {
		protected = func(h http.Handler) http.Handler {
			return authMiddleware.LoadSession(authMiddleware.RequireAuth(h))
		}
	}

	if authEnabled {
		// Auth routes (no session loading needed - remain PUBLIC)
		http.HandleFunc("/login", func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				authHandlers.LoginPage(w, r)
			} else if r.Method == http.MethodPost {
				authHandlers.Login(w, r)
			} else {
				http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			}
		})
		http.HandleFunc("/logout", authHandlers.Logout)

		// Google OAuth routes (if configured - remain PUBLIC)
		if googleHandler != nil && googleHandler.IsConfigured() {
			http.HandleFunc("/auth/google", googleHandler.Redirect)
			http.HandleFunc("/auth/google/callback", googleHandler.Callback)
			log.Println("Google OAuth enabled")
		}

		log.Println("Authentication enabled")
	} else {
		log.Println("Authentication disabled (AUTH_ENABLED=false)")
	}

	// Settings routes (admin only)
	orgHandlers := handlers.NewOrgHandlers(database, templates)
	integrationHandlers := handlers.NewIntegrationHandlers(database, templates, tokenEncryptor, providerManager)

	if authEnabled {
		http.Handle("/settings", protected(http.HandlerFunc(orgHandlers.Settings)))
		http.Handle("/settings/users", protected(http.HandlerFunc(orgHandlers.CreateUser)))
		http.HandleFunc("/settings/users/", func(w http.ResponseWriter, r *http.Request) {
			protected(http.HandlerFunc(orgHandlers.DeleteUser)).ServeHTTP(w, r)
		})

		// Integration routes
		http.Handle("/settings/integrations", protected(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				integrationHandlers.List(w, r)
			} else if r.Method == http.MethodPost {
				integrationHandlers.Create(w, r)
			}
		})))
		http.HandleFunc("/settings/integrations/", func(w http.ResponseWriter, r *http.Request) {
			protected(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, "/delete") {
					integrationHandlers.Delete(w, r)
				} else {
					integrationHandlers.Update(w, r)
				}
			})).ServeHTTP(w, r)
		})
	} else {
		http.Handle("/settings", http.HandlerFunc(orgHandlers.Settings))
		http.Handle("/settings/users", http.HandlerFunc(orgHandlers.CreateUser))
		http.HandleFunc("/settings/users/", orgHandlers.DeleteUser)

		// Integration routes (no auth)
		http.Handle("/settings/integrations", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				integrationHandlers.List(w, r)
			} else if r.Method == http.MethodPost {
				integrationHandlers.Create(w, r)
			}
		}))
		http.HandleFunc("/settings/integrations/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/delete") {
				integrationHandlers.Delete(w, r)
			} else {
				integrationHandlers.Update(w, r)
			}
		})
	}

	// Main routes - conditionally wrapped with protected middleware (LoadSession + RequireAuth)
	mainHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		if path == "/" {
			handler.HandleIndex(w, r)
			return
		}

		if strings.HasPrefix(path, "/repo/") {
			handleRepoRoutes(handler, w, r)
			return
		}

		if path == "/webhook/github" {
			handler.HandleGitHubWebhook(w, r)
			return
		}

		http.NotFound(w, r)
	})

	if authEnabled {
		http.Handle("/", protected(mainHandler))
	} else {
		http.Handle("/", mainHandler)
	}

	// Store the poller for shutdown
	shutdownPoller := poller

	// Set up HTTP server
	server := &http.Server{
		Addr:         ":" + port,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down gracefully...")
		shutdownPoller.Stop() // Stop the poller

		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("HTTP server shutdown error: %v", err)
		}
	}()

	// Start HTTP server
	log.Printf("Server starting on :%s...", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTP server error: %v", err)
	}

	log.Println("Server stopped")
}

// handleRepoRoutes routes requests under /repo/ to the appropriate handler
func handleRepoRoutes(handler *handlers.Handler, w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path

	// Route to settings
	if strings.Contains(path, "/settings") {
		handler.HandleRepositorySettings(w, r)
		return
	}

	// Route to commits browser
	if strings.Contains(path, "/commits") {
		handler.Commits(w, r)
		return
	}

	// Route to delete repository
	if strings.HasSuffix(path, "/delete") && !strings.Contains(path, "/app/") {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler.HandleDeleteRepository(w, r)
		return
	}

	// Route to delete app
	if strings.Contains(path, "/app/") && strings.HasSuffix(path, "/delete") {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler.HandleDeleteApp(w, r)
		return
	}

	// Route to delete pattern
	if strings.Contains(path, "/patterns/") && strings.HasSuffix(path, "/delete") {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handler.HandleDeletePattern(w, r)
		return
	}

	// Route to refresh (POST) or view (GET) repository
	if r.Method == http.MethodPost {
		handler.HandleRefresh(w, r)
		return
	}

	handler.HandleRepositoryView(w, r)
}
