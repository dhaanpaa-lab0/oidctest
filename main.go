package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/a-h/templ"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"nexussds.com/oidctest/auth"
	"nexussds.com/oidctest/models"
	"nexussds.com/oidctest/views"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment")
	}

	// Check configuration status
	configStatus := auth.CheckConfigStatus()

	var authProvider *auth.AuthProvider
	var authMiddleware *auth.Middleware

	if configStatus.IsValid {
		// Load configuration
		config := loadConfig()

		// Initialize OIDC provider
		ctx := context.Background()
		var err error
		authProvider, err = auth.NewAuthProvider(ctx, config)
		if err != nil {
			log.Printf("❌ Failed to initialize auth provider: %v", err)
			log.Println("⚠️  Please fix your configuration at /admin/config")
			authProvider = nil
		} else {
			// Initialize middleware
			authMiddleware = &auth.Middleware{
				SessionStore: authProvider.SessionStore,
			}
		}
	} else {
		log.Println("⚠️  Configuration not set or invalid")
		log.Printf("Reason: %s", configStatus.Message)
		log.Println("Please configure OIDC settings at: http://localhost:3000/admin/config")
	}

	// Setup router
	r := chi.NewRouter()

	// Standard middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Add config check middleware - redirects to /admin/config if config is invalid
	r.Use(auth.RequireConfigMiddleware)

	// Admin routes (no auth required - for configuration)
	r.Get("/admin/config", auth.ShowConfigEditor)
	r.Post("/admin/config", auth.SaveConfig)

	// Public routes (only available if auth provider is initialized)
	if authProvider != nil {
		r.Get("/auth/login", authProvider.Login)
		r.Get("/auth/callback", authProvider.Callback)
		r.Get("/auth/logout", authProvider.Logout)
		r.Get("/auth/unauthorized", authProvider.Unauthorized)
	}

	// Protected routes (require authentication) - only if auth is configured
	if authMiddleware != nil {
		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.RequireAuth)

			r.Get("/", func(w http.ResponseWriter, r *http.Request) {
				user := models.UserFromContext(r.Context())
				component := views.Hello("World", user)
				templ.Handler(component).ServeHTTP(w, r)
			})

			r.Get("/hello/{name}", func(w http.ResponseWriter, r *http.Request) {
				name := chi.URLParam(r, "name")
				user := models.UserFromContext(r.Context())
				component := views.Hello(name, user)

				w.Header().Set("Content-Type", "text/html")
				component.Render(r.Context(), w)
			})

			r.Get("/claims", func(w http.ResponseWriter, r *http.Request) {
				user := models.UserFromContext(r.Context())
				claims := auth.GetClaims(r.Context())

				if claims == nil {
					claims = make(map[string]interface{})
				}

				component := views.Claims(user, claims)
				w.Header().Set("Content-Type", "text/html")
				component.Render(r.Context(), w)
			})
		})
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func loadConfig() *auth.Config {
	maxAge := 86400 // Default 24 hours
	if ma := os.Getenv("SESSION_MAX_AGE"); ma != "" {
		if parsed, err := strconv.Atoi(ma); err == nil {
			maxAge = parsed
		}
	}

	return &auth.Config{
		Issuer:        os.Getenv("OIDC_ISSUER"),
		ClientID:      os.Getenv("OIDC_CLIENT_ID"),
		ClientSecret:  os.Getenv("OIDC_CLIENT_SECRET"),
		RedirectURI:   os.Getenv("OIDC_REDIRECT_URI"),
		Scopes:        auth.ParseScopes(os.Getenv("OIDC_SCOPES")),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		SessionMaxAge: maxAge,
	}
}
