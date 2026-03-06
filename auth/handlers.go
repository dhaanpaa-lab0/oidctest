package auth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"net/http"

	"nexussds.com/oidctest/views"
)

const sessionName = "auth-session"

// Login initiates the OIDC authentication flow
func (ap *AuthProvider) Login(w http.ResponseWriter, r *http.Request) {
	// Generate random state for CSRF protection
	state, err := generateRandomState()
	if err != nil {
		log.Printf("Failed to generate state: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Get or create session
	session, err := ap.SessionStore.Get(r, sessionName)
	if err != nil {
		log.Printf("Failed to get session: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Store state and return URL in session
	session.Values["state"] = state
	if returnURL := r.URL.Query().Get("return_url"); returnURL != "" {
		session.Values["return_url"] = returnURL
	}

	if err := session.Save(r, w); err != nil {
		log.Printf("Failed to save session: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Redirect to OIDC provider's authorization endpoint
	authURL := ap.OAuth2Config.AuthCodeURL(state)

	log.Println("========================================")
	log.Println("LOGIN: Redirecting to OIDC provider")
	log.Println("========================================")
	log.Printf("Authorization URL: %s", authURL)
	log.Printf("State (for CSRF): %s", state)
	log.Printf("Return URL after auth: %v", session.Values["return_url"])
	log.Println("========================================")

	http.Redirect(w, r, authURL, http.StatusFound)
}

// Callback handles the OIDC provider callback
func (ap *AuthProvider) Callback(w http.ResponseWriter, r *http.Request) {
	log.Println("========================================")
	log.Println("CALLBACK: Received redirect from OIDC provider")
	log.Println("========================================")
	log.Printf("Full callback URL: %s", r.URL.String())
	log.Printf("Callback path: %s", r.URL.Path)
	log.Printf("Query parameters: %s", r.URL.RawQuery)
	log.Printf("Code parameter: %s", r.URL.Query().Get("code"))
	log.Printf("State parameter: %s", r.URL.Query().Get("state"))
	if errParam := r.URL.Query().Get("error"); errParam != "" {
		log.Printf("❌ Error parameter from provider: %s", errParam)
		log.Printf("Error description: %s", r.URL.Query().Get("error_description"))
	}
	log.Println("========================================")

	// Get session
	session, err := ap.SessionStore.Get(r, sessionName)
	if err != nil {
		log.Printf("❌ Failed to get session: %v", err)
		http.Redirect(w, r, "/auth/unauthorized?error=Session+error", http.StatusFound)
		return
	}

	// Validate state (CSRF protection)
	savedState, ok := session.Values["state"].(string)
	if !ok {
		log.Printf("❌ No state in session")
		http.Redirect(w, r, "/auth/unauthorized?error=Invalid+session+state", http.StatusFound)
		return
	}

	if r.URL.Query().Get("state") != savedState {
		log.Printf("❌ State mismatch: expected %s, got %s", savedState, r.URL.Query().Get("state"))
		http.Error(w, "Invalid state parameter", http.StatusBadRequest)
		return
	}

	log.Println("✅ State validation successful")

	// Exchange authorization code for tokens
	log.Printf("Exchanging authorization code for tokens at: %s", ap.OAuth2Config.Endpoint.TokenURL)
	oauth2Token, err := ap.OAuth2Config.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		log.Printf("❌ Failed to exchange token: %v", err)
		http.Redirect(w, r, "/auth/unauthorized?error=Token+exchange+failed", http.StatusFound)
		return
	}

	log.Println("✅ Token exchange successful")
	log.Printf("Access token received: %s...", oauth2Token.AccessToken[:min(20, len(oauth2Token.AccessToken))])
	log.Printf("Token type: %s", oauth2Token.TokenType)
	log.Printf("Expiry: %v", oauth2Token.Expiry)

	// Extract ID token from OAuth2 token
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)
	if !ok {
		log.Printf("No id_token in OAuth2 token")
		http.Redirect(w, r, "/auth/unauthorized?error=No+ID+token+received", http.StatusFound)
		return
	}

	// Verify ID token
	idToken, err := ap.Verifier.Verify(r.Context(), rawIDToken)
	if err != nil {
		log.Printf("Failed to verify ID token: %v", err)
		http.Redirect(w, r, "/auth/unauthorized?error=Invalid+ID+token", http.StatusFound)
		return
	}

	// Extract all claims from ID token
	var allClaims map[string]interface{}
	if err := idToken.Claims(&allClaims); err != nil {
		log.Printf("Failed to parse claims: %v", err)
		http.Redirect(w, r, "/auth/unauthorized?error=Failed+to+parse+claims", http.StatusFound)
		return
	}

	// Extract specific claims for convenience
	var claims struct {
		Sub   string `json:"sub"`
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	if err := idToken.Claims(&claims); err != nil {
		log.Printf("Failed to parse specific claims: %v", err)
		http.Redirect(w, r, "/auth/unauthorized?error=Failed+to+parse+claims", http.StatusFound)
		return
	}

	// Ensure we have at least a user ID
	if claims.Sub == "" {
		log.Printf("❌ No 'sub' claim in ID token")
		http.Redirect(w, r, "/auth/unauthorized?error=Missing+user+ID", http.StatusFound)
		return
	}

	log.Println("✅ ID token verified and claims extracted")
	log.Printf("User ID (sub): %s", claims.Sub)
	log.Printf("Email: %s", claims.Email)
	log.Printf("Name: %s", claims.Name)
	log.Printf("Total claims received: %d", len(allClaims))

	// Create authenticated session
	session.Values["authenticated"] = true
	session.Values["user_id"] = claims.Sub
	session.Values["email"] = claims.Email
	session.Values["name"] = claims.Name
	session.Values["id_token"] = rawIDToken
	session.Values["claims"] = allClaims

	// Clean up temporary state
	delete(session.Values, "state")

	if err := session.Save(r, w); err != nil {
		log.Printf("Failed to save session: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Redirect to return URL or home
	returnURL := "/"
	if url, ok := session.Values["return_url"].(string); ok && url != "" {
		returnURL = url
		delete(session.Values, "return_url")
		session.Save(r, w)
	}

	log.Println("✅ Authentication successful! Session created.")
	log.Printf("Redirecting user to: %s", returnURL)
	log.Println("========================================")

	http.Redirect(w, r, returnURL, http.StatusFound)
}

// Logout logs out the user and clears their session
func (ap *AuthProvider) Logout(w http.ResponseWriter, r *http.Request) {
	// Get session
	session, err := ap.SessionStore.Get(r, sessionName)
	if err != nil {
		// If we can't get session, just redirect to login
		http.Redirect(w, r, "/auth/login", http.StatusFound)
		return
	}

	// Clear session by setting MaxAge to -1
	session.Options.MaxAge = -1
	if err := session.Save(r, w); err != nil {
		log.Printf("Failed to clear session: %v", err)
	}

	// Redirect to login page
	http.Redirect(w, r, "/auth/login", http.StatusFound)
}

// Unauthorized renders the unauthorized error page
func (ap *AuthProvider) Unauthorized(w http.ResponseWriter, r *http.Request) {
	errorMsg := r.URL.Query().Get("error")
	if errorMsg == "" {
		errorMsg = "You are not authorized to access this resource."
	}

	w.WriteHeader(http.StatusUnauthorized)
	component := views.Unauthorized(errorMsg)
	component.Render(r.Context(), w)
}

// generateRandomState creates a random state string for CSRF protection
func generateRandomState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate random state: %w", err)
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
