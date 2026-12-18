# Deployment checklist — Lab 13

## DEP-01 — Go executable
- [ ] `go mod tidy`
- [ ] `go test ./...`
- [ ] `go build -o build/secure-notes.exe .`

## DEP-02 — local executable persistence
- [ ] Set `LAB12_PASSWORD` (12–72 UTF-8 bytes)
- [ ] Start executable, sign in as `student`
- [ ] Add a note, stop process, start again
- [ ] Confirm note remains in `data/notes.db`

## DEP-03 — Docker persistence
- [ ] `docker compose up --build -d`
- [ ] Add a note at http://127.0.0.1:8084
- [ ] `docker compose down`
- [ ] `docker compose up -d`
- [ ] Confirm note remains in named volume `notes-data`

## DEP-04 — repeatability
- [ ] Another team member follows README without undocumented steps
- [ ] Record OS, Go/Docker versions and test output

## DEP-05 — backup/restore (future backlog)
- [ ] Stop app or use SQLite online backup procedure
- [ ] Copy database to isolated test data directory
- [ ] Start app against restored copy and verify note retrieval

## DEP-06 — managed database (future backlog)
- [ ] Evaluate PostgreSQL managed service
- [ ] Define migration plan and connection-secret handling
- [ ] Replace in-memory sessions with shared session store before scaling replicas
