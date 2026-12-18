package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type noteRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("body must contain one JSON object")
	}
	return nil
}
func (a *app) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}
func (a *app) serveIndex(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}
func (a *app) csrf(w http.ResponseWriter, r *http.Request) {
	_, s, ok := a.sessionFor(r)
	if ok {
		writeJSON(w, 200, map[string]string{"token": s.CSRF})
		return
	}
	token, err := a.issuePreAuth(w)
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	writeJSON(w, 200, map[string]string{"token": token})
}
func (a *app) login(w http.ResponseWriter, r *http.Request) {
	if !a.validPreAuth(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	var in loginRequest
	if err := decodeJSON(w, r, &in); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	if in.Username != "student" || !a.loginPasswordOK(in.Password) {
		http.Error(w, "unauthorized", 401)
		return
	}
	a.consumePreAuth(r)
	if err := a.newSession(w, "student"); err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "preauth", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	writeJSON(w, 200, map[string]string{"message": "ok"})
}
func (a *app) logout(w http.ResponseWriter, r *http.Request) {
	c, _ := r.Cookie("session")
	if c != nil {
		a.mu.Lock()
		delete(a.sessions, c.Value)
		a.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: "session", Value: "", Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	writeJSON(w, 200, map[string]string{"message": "logged out"})
}
func (a *app) listNotes(w http.ResponseWriter, r *http.Request) {
	_, s, _ := a.sessionFor(r)
	q := r.URL.Query().Get("q")
	if len([]rune(q)) > 100 {
		http.Error(w, "query too long", 400)
		return
	}
	notes, err := findNotes(a.db, s.Owner, q)
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	writeJSON(w, 200, notes)
}
func (a *app) createNote(w http.ResponseWriter, r *http.Request) {
	_, s, _ := a.sessionFor(r)
	var in noteRequest
	if err := decodeJSON(w, r, &in); err != nil {
		http.Error(w, "bad request", 400)
		return
	}
	if strings.TrimSpace(in.Title) == "" || strings.TrimSpace(in.Content) == "" || len([]rune(in.Title)) > 100 || len([]rune(in.Content)) > 2000 {
		http.Error(w, "invalid note", 400)
		return
	}
	n, err := addNote(a.db, s.Owner, in.Title, in.Content)
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	writeJSON(w, 201, n)
}
func (a *app) deleteNote(w http.ResponseWriter, r *http.Request) {
	_, s, _ := a.sessionFor(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		http.Error(w, "bad id", 400)
		return
	}
	ok, err := removeNote(a.db, s.Owner, id)
	if err != nil {
		http.Error(w, "internal error", 500)
		return
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(204)
}
