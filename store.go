package main

import (
	"database/sql"
	_ "modernc.org/sqlite"
	"time"
)

type Note struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

func openStore(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err = db.Exec(`PRAGMA journal_mode=WAL`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS notes (id INTEGER PRIMARY KEY AUTOINCREMENT, owner TEXT NOT NULL, title TEXT NOT NULL, content TEXT NOT NULL, created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP)`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_notes_owner ON notes(owner)`); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
func addNote(db *sql.DB, owner, title, content string) (Note, error) {
	res, err := db.Exec(`INSERT INTO notes(owner,title,content) VALUES(?,?,?)`, owner, title, content)
	if err != nil {
		return Note{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Note{}, err
	}
	return getNote(db, owner, id)
}
func getNote(db *sql.DB, owner string, id int64) (Note, error) {
	var n Note
	err := db.QueryRow(`SELECT id,title,content,created_at FROM notes WHERE owner=? AND id=?`, owner, id).Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt)
	return n, err
}
func findNotes(db *sql.DB, owner, q string) ([]Note, error) {
	rows, err := db.Query(`SELECT id,title,content,created_at FROM notes WHERE owner=? AND (instr(title,?)>0 OR instr(content,?)>0) ORDER BY id DESC`, owner, q, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Note{}
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
func removeNote(db *sql.DB, owner string, id int64) (bool, error) {
	res, err := db.Exec(`DELETE FROM notes WHERE owner=? AND id=?`, owner, id)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
