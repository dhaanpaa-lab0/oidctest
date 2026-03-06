package auth

import (
	"context"
	"fmt"
	"log"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gorilla/sessions"
	"golang.org/x/oauth2"
)

// AuthProvider holds the OIDC provider configuration and session store
type AuthProvider struct {
	Provider     *oidc.Provider
	OAuth2Config *oauth2.Config
	Verifier     *oidc.IDTokenVerifier
	SessionStore sessions.Store
}

// NewAuthProvider initializes the OIDC provider and creates an AuthProvider
func NewAuthProvider(ctx context.Context, config *Config) (*AuthProvider, error) {
	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	log.Println("========================================")
	log.Println("OIDC Configuration Debug Information")
	log.Println("========================================")
	log.Printf("Issuer URL: %s", config.Issuer)
	log.Printf("Discovery endpoint will be: %s/.well-known/openid-configuration", config.Issuer)
	log.Printf("Client ID: %s", config.ClientID)
	log.Printf("Redirect URI: %s", config.RedirectURI)
	log.Printf("Scopes: %v", config.Scopes)
	log.Println("========================================")

	// Initialize OIDC provider with automatic discovery
	log.Printf("Attempting OIDC provider discovery at: %s/.well-known/openid-configuration", config.Issuer)
	provider, err := oidc.NewProvider(ctx, config.Issuer)
	if err != nil {
		log.Printf("❌ OIDC provider discovery failed!")
		log.Printf("Error: %v", err)
		log.Printf("Common issues with Dex:")
		log.Printf("  1. Issuer URL must match exactly what Dex is configured with")
		log.Printf("  2. For Dex, issuer might need full path like: http://dex.example.com:5556/dex")
		log.Printf("  3. Check that Dex is running and accessible at: %s", config.Issuer)
		log.Printf("  4. Try: curl %s/.well-known/openid-configuration", config.Issuer)
		return nil, fmt.Errorf("failed to initialize OIDC provider: %w", err)
	}

	log.Println("✅ OIDC provider discovery successful!")

	// Get endpoint information
	endpoint := provider.Endpoint()
	log.Println("========================================")
	log.Println("Discovered OIDC Endpoints:")
	log.Println("========================================")
	log.Printf("Authorization Endpoint: %s", endpoint.AuthURL)
	log.Printf("Token Endpoint: %s", endpoint.TokenURL)
	log.Println("========================================")

	// Create OAuth2 configuration
	oauth2Config := &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		RedirectURL:  config.RedirectURI,
		Endpoint:     endpoint,
		Scopes:       config.Scopes,
	}

	log.Printf("OAuth2 Config created with redirect URI: %s", oauth2Config.RedirectURL)

	// Create ID token verifier
	verifier := provider.Verifier(&oidc.Config{
		ClientID: config.ClientID,
	})

	// Create in-memory session store
	sessionStore := NewInMemoryStore([]byte(config.SessionSecret), config.SessionMaxAge)

	log.Println("✅ OIDC Authentication Provider initialized successfully!")
	log.Println("========================================")

	return &AuthProvider{
		Provider:     provider,
		OAuth2Config: oauth2Config,
		Verifier:     verifier,
		SessionStore: sessionStore,
	}, nil
}
