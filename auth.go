package main

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type session struct {
	Owner   string
	CSRF    string
	Expires time.Time
}
type app struct {
	db           *sql.DB
	passwordHash []byte
	mu           sync.Mutex
	sessions     map[string]session
	preauth      map[string]string
}

func newApp(db *sql.DB, password string) (*app, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &app{db: db, passwordHash: h, sessions: map[string]session{}, preauth: map[string]string{}}, nil
}
func randomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func (a *app) sessionFor(r *http.Request) (string, session, bool) {
	c, err := r.Cookie("session")
	if err != nil {
		return "", session{}, false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	s, ok := a.sessions[c.Value]
	if !ok || time.Now().After(s.Expires) {
		delete(a.sessions, c.Value)
		return "", session{}, false
	}
	return c.Value, s, true
}
func (a *app) newSession(w http.ResponseWriter, owner string) error {
	id, err := randomToken()
	if err != nil {
		return err
	}
	csrf, err := randomToken()
	if err != nil {
		return err
	}
	a.mu.Lock()
	a.sessions[id] = session{Owner: owner, CSRF: csrf, Expires: time.Now().Add(12 * time.Hour)}
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "session", Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: false, Expires: time.Now().Add(12 * time.Hour)})
	return nil
}
func (a *app) validCSRF(r *http.Request) bool {
	_, s, ok := a.sessionFor(r)
	if !ok {
		return false
	}
	got := r.Header.Get("X-CSRF-Token")
	return len(got) == len(s.CSRF) && subtle.ConstantTimeCompare([]byte(got), []byte(s.CSRF)) == 1
}
func (a *app) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, _, ok := a.sessionFor(r); !ok {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != "GET" && !a.validCSRF(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}
func (a *app) loginPasswordOK(p string) bool {
	return bcrypt.CompareHashAndPassword(a.passwordHash, []byte(p)) == nil
}

func (a *app) issuePreAuth(w http.ResponseWriter) (string, error) {
	id, err := randomToken()
	if err != nil {
		return "", err
	}
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	a.mu.Lock()
	a.preauth[id] = token
	a.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: "preauth", Value: id, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 600})
	return token, nil
}
func (a *app) validPreAuth(r *http.Request) bool {
	c, err := r.Cookie("preauth")
	if err != nil {
		return false
	}
	a.mu.Lock()
	token, ok := a.preauth[c.Value]
	a.mu.Unlock()
	if !ok {
		return false
	}
	got := r.Header.Get("X-CSRF-Token")
	return len(got) == len(token) && subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}
func (a *app) consumePreAuth(r *http.Request) {
	c, err := r.Cookie("preauth")
	if err != nil {
		return
	}
	a.mu.Lock()
	delete(a.preauth, c.Value)
	a.mu.Unlock()
}
