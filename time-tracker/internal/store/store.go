// Package store handles persistence of time-tracker data in SQLite.
package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"timetracker/internal/model"
)

// Store wraps the SQLite database.
type Store struct {
	db *sql.DB
}

// DefaultPath returns the database file location inside the user's config dir.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "time-tracker", "data.db"), nil
}

const schema = `
CREATE TABLE IF NOT EXISTS clients (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    email       TEXT NOT NULL DEFAULT '',
    hourly_rate REAL NOT NULL DEFAULT 0,
    currency    TEXT NOT NULL DEFAULT 'USD'
);
CREATE TABLE IF NOT EXISTS entries (
    id          TEXT PRIMARY KEY,
    client_id   TEXT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    date        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    minutes     INTEGER NOT NULL DEFAULT 0,
    rate        REAL NOT NULL DEFAULT 0,
    billed      INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_entries_client ON entries(client_id);
CREATE INDEX IF NOT EXISTS idx_entries_date ON entries(date);
`

// Open opens (creating if needed) the database at path and applies the schema.
// If the database is empty and a legacy data.json sits beside it, that file is
// imported once and renamed to data.json.imported.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	s := &Store{db: db}
	if err := s.maybeImportJSON(filepath.Join(filepath.Dir(path), "data.json")); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the underlying database handle.
func (s *Store) Close() error { return s.db.Close() }

// maybeImportJSON imports a legacy JSON document if the DB is empty and the
// file exists, then renames the file so it is not re-imported.
func (s *Store) maybeImportJSON(jsonPath string) error {
	var n int
	if err := s.db.QueryRow(`SELECT count(*) FROM clients`).Scan(&n); err != nil {
		return err
	}
	if n > 0 {
		return nil
	}
	b, err := os.ReadFile(jsonPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var data model.Data
	if err := json.Unmarshal(b, &data); err != nil {
		return err // leave the file in place for inspection
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, c := range data.Clients {
		if _, err := tx.Exec(
			`INSERT INTO clients(id,name,email,hourly_rate,currency) VALUES(?,?,?,?,?)`,
			c.ID, c.Name, c.Email, c.HourlyRate, c.Currency); err != nil {
			return err
		}
	}
	for _, e := range data.Entries {
		if _, err := tx.Exec(
			`INSERT INTO entries(id,client_id,date,description,minutes,rate,billed) VALUES(?,?,?,?,?,?,?)`,
			e.ID, e.ClientID, e.Date.Format(time.RFC3339), e.Description, e.Minutes, e.Rate, boolToInt(e.Billed)); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return os.Rename(jsonPath, jsonPath+".imported")
}

// Snapshot returns all clients and entries for read-only UI rendering.
func (s *Store) Snapshot() model.Data {
	var out model.Data
	crows, err := s.db.Query(`SELECT id,name,email,hourly_rate,currency FROM clients ORDER BY name COLLATE NOCASE`)
	if err == nil {
		defer crows.Close()
		for crows.Next() {
			var c model.Client
			if err := crows.Scan(&c.ID, &c.Name, &c.Email, &c.HourlyRate, &c.Currency); err == nil {
				out.Clients = append(out.Clients, c)
			}
		}
	}
	erows, err := s.db.Query(`SELECT id,client_id,date,description,minutes,rate,billed FROM entries ORDER BY date`)
	if err == nil {
		defer erows.Close()
		for erows.Next() {
			var e model.TimeEntry
			var dateStr string
			var billed int
			if err := erows.Scan(&e.ID, &e.ClientID, &dateStr, &e.Description, &e.Minutes, &e.Rate, &billed); err == nil {
				e.Date, _ = time.Parse(time.RFC3339, dateStr)
				e.Billed = billed != 0
				out.Entries = append(out.Entries, e)
			}
		}
	}
	return out
}

// DB exposes the underlying handle for read-only analytics queries.
func (s *Store) DB() *sql.DB { return s.db }

// --- Clients ---

// AddClient inserts a new client and returns it with a generated ID.
func (s *Store) AddClient(c model.Client) (model.Client, error) {
	c.ID = newID()
	_, err := s.db.Exec(
		`INSERT INTO clients(id,name,email,hourly_rate,currency) VALUES(?,?,?,?,?)`,
		c.ID, c.Name, c.Email, c.HourlyRate, c.Currency)
	return c, err
}

// UpdateClient updates a client matched by ID.
func (s *Store) UpdateClient(c model.Client) error {
	res, err := s.db.Exec(
		`UPDATE clients SET name=?,email=?,hourly_rate=?,currency=? WHERE id=?`,
		c.Name, c.Email, c.HourlyRate, c.Currency, c.ID)
	return checkAffected(res, err, "client not found")
}

// DeleteClient removes a client; its entries cascade-delete.
func (s *Store) DeleteClient(id string) error {
	_, err := s.db.Exec(`DELETE FROM clients WHERE id=?`, id)
	return err
}

// --- Entries ---

// AddEntry inserts a new entry and returns it with a generated ID.
func (s *Store) AddEntry(e model.TimeEntry) (model.TimeEntry, error) {
	e.ID = newID()
	_, err := s.db.Exec(
		`INSERT INTO entries(id,client_id,date,description,minutes,rate,billed) VALUES(?,?,?,?,?,?,?)`,
		e.ID, e.ClientID, e.Date.Format(time.RFC3339), e.Description, e.Minutes, e.Rate, boolToInt(e.Billed))
	return e, err
}

// UpdateEntry updates an entry matched by ID.
func (s *Store) UpdateEntry(e model.TimeEntry) error {
	res, err := s.db.Exec(
		`UPDATE entries SET client_id=?,date=?,description=?,minutes=?,rate=?,billed=? WHERE id=?`,
		e.ClientID, e.Date.Format(time.RFC3339), e.Description, e.Minutes, e.Rate, boolToInt(e.Billed), e.ID)
	return checkAffected(res, err, "entry not found")
}

// DeleteEntry removes an entry by ID.
func (s *Store) DeleteEntry(id string) error {
	_, err := s.db.Exec(`DELETE FROM entries WHERE id=?`, id)
	return err
}

// MarkBilled sets the billed flag for the given entry IDs.
func (s *Store) MarkBilled(ids map[string]bool, billed bool) error {
	if len(ids) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.Prepare(`UPDATE entries SET billed=? WHERE id=?`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for id := range ids {
		if _, err := stmt.Exec(boolToInt(billed), id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func checkAffected(res sql.Result, err error, notFound string) error {
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New(notFound)
	}
	return nil
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
