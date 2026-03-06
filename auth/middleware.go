package auth

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/sessions"
)

// Middleware provides authentication middleware
type Middleware struct {
	SessionStore sessions.Store
}

// RequireAuth is a middleware that requires authentication for a route
func (m *Middleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get session
		session, err := m.SessionStore.Get(r, sessionName)
		if err != nil {
			log.Printf("Session error: %v", err)
			// Session error, redirect to login
			http.Redirect(w, r, "/auth/login?return_url="+r.URL.Path, http.StatusFound)
			return
		}

		// Check if authenticated
		authenticated, ok := session.Values["authenticated"].(bool)
		if !ok || !authenticated {
			// Not authenticated, redirect to login
			http.Redirect(w, r, "/auth/login?return_url="+r.URL.Path, http.StatusFound)
			return
		}

		// Add user info to request context
		ctx := r.Context()
		if userID, ok := session.Values["user_id"].(string); ok {
			ctx = context.WithValue(ctx, "user_id", userID)
		}
		if email, ok := session.Values["email"].(string); ok {
			ctx = context.WithValue(ctx, "user_email", email)
		}
		if name, ok := session.Values["name"].(string); ok {
			ctx = context.WithValue(ctx, "user_name", name)
		}
		if claims, ok := session.Values["claims"].(map[string]interface{}); ok {
			ctx = context.WithValue(ctx, "claims", claims)
		}

		// Proceed to next handler with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetClaims extracts claims from the request context
func GetClaims(ctx context.Context) map[string]interface{} {
	if claims, ok := ctx.Value("claims").(map[string]interface{}); ok {
		return claims
	}
	return nil
}
