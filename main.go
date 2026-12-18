package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	password := os.Getenv("LAB12_PASSWORD")
	if len(password) < 12 {
		log.Fatal("LAB12_PASSWORD must contain at least 12 characters")
	}
	if len([]byte(password)) > 72 {
		log.Fatal("LAB12_PASSWORD must not exceed 72 UTF-8 bytes")
	}
	dataDir := envOr("DATA_DIR", "./data")
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		log.Fatal(err)
	}
	db, err := openStore(filepath.Join(dataDir, "notes.db"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	app, err := newApp(db, password)
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", app.serveIndex)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /csrf", app.csrf)
	mux.HandleFunc("POST /login", app.login)
	mux.HandleFunc("POST /logout", app.requireAuth(app.logout))
	mux.HandleFunc("GET /api/notes", app.requireAuth(app.listNotes))
	mux.HandleFunc("POST /api/notes", app.requireAuth(app.createNote))
	mux.HandleFunc("DELETE /api/notes/{id}", app.requireAuth(app.deleteNote))
	handler := app.securityHeaders(mux)
	addr := envOr("ADDR", "127.0.0.1:8082")
	srv := &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Secure Notes Web listening on http://%s", addr)
	log.Fatal(srv.ListenAndServe())
}
func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
