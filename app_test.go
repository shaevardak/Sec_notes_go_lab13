package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func testApp(t *testing.T) *app {
	t.Helper()
	db, err := openStore(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a, err := newApp(db, "correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	return a
}
func TestParameterizedSearchAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.db")
	db, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	n, err := addNote(db, "student", "O'Connor 100%_notes", "hello")
	if err != nil {
		t.Fatal(err)
	}
	got, err := findNotes(db, "student", "%_")
	if err != nil || len(got) != 1 || got[0].ID != n.ID {
		t.Fatalf("unexpected search result: %#v %v", got, err)
	}
	if _, err := findNotes(db, "student", "' OR 1=1 --"); err != nil {
		t.Fatal(err)
	} else if x, _ := findNotes(db, "student", "' OR 1=1 --"); len(x) != 0 {
		t.Fatal("injection-like string returned records")
	}
	db.Close()
	db2, err := openStore(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	if _, err := getNote(db2, "student", n.ID); err != nil {
		t.Fatal("note did not persist:", err)
	}
}
func TestLoginAndCSRFProtectedCreate(t *testing.T) {
	a := testApp(t)
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("GET /csrf", a.csrf)
	mux.HandleFunc("POST /api/notes", a.requireAuth(a.createNote))
	h := a.securityHeaders(mux)
	preReq := httptest.NewRequest("GET", "/csrf", nil)
	preW := httptest.NewRecorder()
	h.ServeHTTP(preW, preReq)
	var preToken struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(preW.Body.Bytes(), &preToken)
	var preCookie *http.Cookie
	for _, c := range preW.Result().Cookies() {
		if c.Name == "preauth" {
			preCookie = c
		}
	}
	body, _ := json.Marshal(loginRequest{Username: "student", Password: "correct-horse-battery"})
	loginReq := httptest.NewRequest("POST", "/login", bytes.NewReader(body))
	loginReq.AddCookie(preCookie)
	loginReq.Header.Set("X-CSRF-Token", preToken.Token)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, loginReq)
	if w.Code != 200 {
		t.Fatalf("login: %d", w.Code)
	}
	cookies := w.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "session" {
			sessionCookie = c
		}
	}
	if sessionCookie == nil || !sessionCookie.HttpOnly || sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("secure session cookie missing flags")
	}
	req := httptest.NewRequest("POST", "/api/notes", bytes.NewBufferString(`{"title":"x","content":"y"}`))
	req.AddCookie(sessionCookie)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Fatalf("expected 403 without CSRF, got %d", w.Code)
	}
	cr := httptest.NewRequest("GET", "/csrf", nil)
	cr.AddCookie(sessionCookie)
	cw := httptest.NewRecorder()
	h.ServeHTTP(cw, cr)
	var token struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(cw.Body.Bytes(), &token)
	req = httptest.NewRequest("POST", "/api/notes", bytes.NewBufferString(`{"title":"x","content":"y"}`))
	req.AddCookie(sessionCookie)
	req.Header.Set("X-CSRF-Token", token.Token)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 201 {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}
func TestMain(m *testing.M) { os.Exit(m.Run()) }
