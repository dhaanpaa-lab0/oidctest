package auth

import (
	"fmt"
	"strings"
)

// Config holds the OIDC and session configuration
type Config struct {
	Issuer        string
	ClientID      string
	ClientSecret  string
	RedirectURI   string
	Scopes        []string
	SessionSecret string
	SessionMaxAge int
}

// Validate checks that all required configuration is present
func (c *Config) Validate() error {
	if c.Issuer == "" {
		return fmt.Errorf("OIDC_ISSUER is required")
	}
	if c.ClientID == "" {
		return fmt.Errorf("OIDC_CLIENT_ID is required")
	}
	if c.ClientSecret == "" {
		return fmt.Errorf("OIDC_CLIENT_SECRET is required")
	}
	if c.RedirectURI == "" {
		return fmt.Errorf("OIDC_REDIRECT_URI is required")
	}
	if c.SessionSecret == "" {
		return fmt.Errorf("SESSION_SECRET is required")
	}
	if len(c.SessionSecret) < 32 {
		return fmt.Errorf("SESSION_SECRET must be at least 32 characters")
	}
	if len(c.Scopes) == 0 {
		c.Scopes = []string{"openid", "profile", "email"}
	}
	if c.SessionMaxAge <= 0 {
		c.SessionMaxAge = 86400 // Default 24 hours
	}
	return nil
}

// ParseScopes converts a space-separated scope string to a slice
func ParseScopes(scopeStr string) []string {
	if scopeStr == "" {
		return []string{"openid", "profile", "email"}
	}
	// Handle quotes if present
	scopeStr = strings.Trim(scopeStr, "'\"")
	return strings.Fields(scopeStr)
}
