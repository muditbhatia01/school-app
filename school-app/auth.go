package main

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Session struct {
	UserID   int
	Username string
	Role     string
	CSRF     string
	Expires  time.Time
}

func (s Session) IsAdmin() bool { return s.Role == "admin" }

const cookieName = "session_id"

var sessionTTL = 30 * time.Minute
var secureCookies = os.Getenv("SECURE_COOKIES") == "1"

var (
	sessions   = map[string]Session{}
	sessionsMu sync.Mutex
)

func newToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

func startSession(w http.ResponseWriter, s Session) Session {
	token := newToken()
	s.CSRF = newToken()
	s.Expires = time.Now().Add(sessionTTL)
	sessionsMu.Lock()
	sessions[token] = s
	sessionsMu.Unlock()
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", HttpOnly: true,
		Secure: secureCookies, SameSite: http.SameSiteLaxMode,
	})
	return s
}

func currentSession(r *http.Request) (Session, bool) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return Session{}, false
	}
	sessionsMu.Lock()
	defer sessionsMu.Unlock()
	s, ok := sessions[c.Value]
	if !ok {
		return Session{}, false
	}
	if time.Now().After(s.Expires) {
		delete(sessions, c.Value)
		return Session{}, false
	}
	s.Expires = time.Now().Add(sessionTTL)
	sessions[c.Value] = s
	return s, true
}

func endSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		sessionsMu.Lock()
		delete(sessions, c.Value)
		sessionsMu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true, Secure: secureCookies, SameSite: http.SameSiteLaxMode})
}

func cleanupSessions() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for range t.C {
		now := time.Now()
		sessionsMu.Lock()
		for token, s := range sessions {
			if now.After(s.Expires) {
				delete(sessions, token)
			}
		}
		sessionsMu.Unlock()
	}
}

type protectedHandler func(http.ResponseWriter, *http.Request, Session)

func csrfOK(r *http.Request, s Session) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	token := r.Header.Get("X-CSRF-Token")
	if token == "" {
		token = r.PostFormValue("csrf")
	}
	return subtle.ConstantTimeCompare([]byte(token), []byte(s.CSRF)) == 1
}

func requireLogin(next protectedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := currentSession(r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		if !csrfOK(r, s) {
			http.Error(w, "403 - Invalid or missing CSRF token.", http.StatusForbidden)
			return
		}
		next(w, r, s)
	}
}

func requireAdmin(next protectedHandler) http.HandlerFunc {
	return requireLogin(func(w http.ResponseWriter, r *http.Request, s Session) {
		if !s.IsAdmin() {
			http.Error(w, "403 - Admins only.", http.StatusForbidden)
			return
		}
		next(w, r, s)
	})
}

func authenticate(username, password string) (Session, bool, error) {
	var s Session
	var hash string
	err := db.QueryRow("SELECT id, username, password, role FROM users WHERE username = ?", username).
		Scan(&s.UserID, &s.Username, &hash, &s.Role)
	if err != nil {
		if err.Error() == "sql: no rows in result set" {
			return Session{}, false, nil
		}
		return Session{}, false, err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return Session{}, false, nil
	}
	return s, true, nil
}
