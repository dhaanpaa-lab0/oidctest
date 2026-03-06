package auth

import (
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/sessions"
)

// InMemoryStore implements gorilla/sessions.Store interface using an in-memory map
type InMemoryStore struct {
	sessions map[string]*sessionData
	mu       sync.RWMutex
	options  *sessions.Options
	maxAge   int
}

// sessionData holds session information with creation timestamp
type sessionData struct {
	values    map[interface{}]interface{}
	createdAt time.Time
}

// NewInMemoryStore creates a new in-memory session store
func NewInMemoryStore(keyPairs []byte, maxAge int) *InMemoryStore {
	store := &InMemoryStore{
		sessions: make(map[string]*sessionData),
		maxAge:   maxAge,
		options: &sessions.Options{
			Path:     "/",
			MaxAge:   maxAge,
			HttpOnly: true,
			Secure:   false, // Set to true in production with HTTPS
			SameSite: http.SameSiteLaxMode,
		},
	}

	// Start cleanup goroutine
	go store.cleanupExpired()

	return store
}

// Get returns a session for the given name
func (s *InMemoryStore) Get(r *http.Request, name string) (*sessions.Session, error) {
	return sessions.GetRegistry(r).Get(s, name)
}

// New creates a new session
func (s *InMemoryStore) New(r *http.Request, name string) (*sessions.Session, error) {
	session := sessions.NewSession(s, name)
	opts := *s.options
	session.Options = &opts
	session.IsNew = true

	// Try to get session ID from cookie
	if cookie, err := r.Cookie(name); err == nil {
		session.ID = cookie.Value

		// Try to load existing session
		s.mu.RLock()
		data, exists := s.sessions[session.ID]
		s.mu.RUnlock()

		if exists && !s.isExpired(data) {
			session.Values = data.values
			session.IsNew = false
		}
	}

	return session, nil
}

// Save persists the session
func (s *InMemoryStore) Save(r *http.Request, w http.ResponseWriter, session *sessions.Session) error {
	// Generate session ID if new
	if session.ID == "" {
		session.ID = generateSessionID()
	}

	// Delete session if MaxAge < 0
	if session.Options.MaxAge < 0 {
		s.mu.Lock()
		delete(s.sessions, session.ID)
		s.mu.Unlock()

		// Delete cookie
		http.SetCookie(w, sessions.NewCookie(session.Name(), "", session.Options))
		return nil
	}

	// Save session data
	s.mu.Lock()
	s.sessions[session.ID] = &sessionData{
		values:    session.Values,
		createdAt: time.Now(),
	}
	s.mu.Unlock()

	// Set cookie
	http.SetCookie(w, sessions.NewCookie(session.Name(), session.ID, session.Options))
	return nil
}

// isExpired checks if a session has expired
func (s *InMemoryStore) isExpired(data *sessionData) bool {
	return time.Since(data.createdAt) > time.Duration(s.maxAge)*time.Second
}

// cleanupExpired removes expired sessions periodically
func (s *InMemoryStore) cleanupExpired() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		s.mu.Lock()
		for id, data := range s.sessions {
			if s.isExpired(data) {
				delete(s.sessions, id)
			}
		}
		s.mu.Unlock()
	}
}

// generateSessionID creates a random session ID
func generateSessionID() string {
	return sessions.NewCookie("", "", &sessions.Options{}).Value
}
