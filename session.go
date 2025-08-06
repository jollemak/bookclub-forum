package main

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"sync"
	"time"
)

type Session struct {
	Email     string
	CreatedAt time.Time
}

type SessionManager struct {
	sessions map[string]Session
	mu       sync.RWMutex
}

// NewSessionManager initializes a new session manager returning a pointer to it
func NewSessionManager() *SessionManager {
	return &SessionManager{
		sessions: make(map[string]Session),
	}
}

// CreateSession creates a new session for the given email and returns its session token
func (sm *SessionManager) CreateSession(email string) string {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	token := generateToken()
	sm.sessions[token] = Session{
		Email:     email,
		CreatedAt: time.Now(),
	}
	return token
}

// GetSession retrieves a session by its token and returns it along with a boolean indicating if it exists
func (sm *SessionManager) GetSession(token string) (Session, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, exists := sm.sessions[token]
	return session, exists
}

// DeleteSession deletes a session by its token
func (sm *SessionManager) DeleteSession(token string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	delete(sm.sessions, token)
}

// generateToken generates a random token for the session
func generateToken() string {
	b := make([]byte, 16)        // allocate 16 bytes
	rand.Read(b)                 // fill with cryptographically secure random data
	return hex.EncodeToString(b) // convert bytes to a readable hex string
}

// getUsernameFromSession retrieves the username of the currently logged-in user from cookie
func getUsernameFromSession(r *http.Request) string {
	if sessionManager == nil {
		log.Println("Session manager is not initialized")
		return ""
	}

	// retrieveing the token from the cookie
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return ""
	}

	// retrieving email using token
	session, exists := sessionManager.GetSession(cookie.Value)
	if !exists {
		return ""
	}
	email := session.Email

	// get username from db using email we retrieved before
	var username string
	err = dbManager.QueryRow("SELECT username FROM users WHERE email = ?", email).Scan(&username)
	if err != nil {
		return ""
	}

	return username
}

// getEmailFromSession retrieves the email of the currently logged-in user from cookie
func getEmailFromSession(r *http.Request) string {
	if sessionManager == nil {
		log.Println("Session manager is not initialized")
		return ""
	}

	// retrieveing the token from the cookie
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return ""
	}

	// retrieving email using token
	session, exists := sessionManager.GetSession(cookie.Value)
	if !exists {
		return ""
	}
	email := session.Email

	return email
}

// loggedInCheck checks if the user is logged in
func loggedInCheck(w http.ResponseWriter, r *http.Request, redirect bool) bool {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		if redirect {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
		return false
	}

	// if session exists, user is logged in
	_, exists := sessionManager.GetSession(cookie.Value)
	if !exists {
		if redirect {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
		return false
	}

	return true
}
