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
CREATE TABLE IF NOT EXISTS projects (
    id          TEXT PRIMARY KEY,
    client_id   TEXT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT 'Active'
);
CREATE TABLE IF NOT EXISTS entries (
    id          TEXT PRIMARY KEY,
    client_id   TEXT NOT NULL REFERENCES clients(id) ON DELETE CASCADE,
    project_id  TEXT NOT NULL DEFAULT '',
    date        TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    minutes     INTEGER NOT NULL DEFAULT 0,
    rate        REAL NOT NULL DEFAULT 0,
    billed      INTEGER NOT NULL DEFAULT 0,
    category    TEXT NOT NULL DEFAULT '',
    status      TEXT NOT NULL DEFAULT '',
    highlight   INTEGER NOT NULL DEFAULT 0,
    blocker     INTEGER NOT NULL DEFAULT 0,
    tags        TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_entries_client ON entries(client_id);
CREATE INDEX IF NOT EXISTS idx_entries_date ON entries(date);
CREATE INDEX IF NOT EXISTS idx_projects_client ON projects(client_id);
`

// entryColumns are the journaling columns added after the original schema. On
// databases created before the work-journal pivot the entries table lacks them,
// so migrate() adds any that are missing.
var entryColumns = []struct{ name, def string }{
	{"project_id", "TEXT NOT NULL DEFAULT ''"},
	{"category", "TEXT NOT NULL DEFAULT ''"},
	{"status", "TEXT NOT NULL DEFAULT ''"},
	{"highlight", "INTEGER NOT NULL DEFAULT 0"},
	{"blocker", "INTEGER NOT NULL DEFAULT 0"},
	{"tags", "TEXT NOT NULL DEFAULT ''"},
}

// migrate brings an existing database up to the current schema by adding any
// missing journaling columns to the entries table. It is idempotent: CREATE
// TABLE IF NOT EXISTS never alters an existing table, so newly-added columns
// must be applied here for databases that predate the work-journal pivot.
func migrate(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(entries)`)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		have[name] = true
	}
	rows.Close()
	for _, c := range entryColumns {
		if have[c.name] {
			continue
		}
		if _, err := db.Exec(`ALTER TABLE entries ADD COLUMN ` + c.name + ` ` + c.def); err != nil {
			return err
		}
	}
	// The project_id index must be created after the column exists (on legacy
	// databases it is added by the loop above).
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_entries_project ON entries(project_id)`); err != nil {
		return err
	}
	return nil
}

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
	if err := migrate(db); err != nil {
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
	for _, p := range data.Projects {
		if _, err := tx.Exec(
			`INSERT INTO projects(id,client_id,name,description,status) VALUES(?,?,?,?,?)`,
			p.ID, p.ClientID, p.Name, p.Description, p.Status); err != nil {
			return err
		}
	}
	for _, e := range data.Entries {
		if _, err := tx.Exec(
			`INSERT INTO entries(id,client_id,project_id,date,description,minutes,rate,billed,category,status,highlight,blocker,tags)
			 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			e.ID, e.ClientID, e.ProjectID, e.Date.Format(time.RFC3339), e.Description, e.Minutes, e.Rate, boolToInt(e.Billed),
			e.Category, e.Status, boolToInt(e.Highlight), boolToInt(e.Blocker), model.TagsString(e.Tags)); err != nil {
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
	prows, err := s.db.Query(`SELECT id,client_id,name,description,status FROM projects ORDER BY name COLLATE NOCASE`)
	if err == nil {
		defer prows.Close()
		for prows.Next() {
			var p model.Project
			if err := prows.Scan(&p.ID, &p.ClientID, &p.Name, &p.Description, &p.Status); err == nil {
				out.Projects = append(out.Projects, p)
			}
		}
	}
	erows, err := s.db.Query(`SELECT id,client_id,project_id,date,description,minutes,rate,billed,category,status,highlight,blocker,tags FROM entries ORDER BY date`)
	if err == nil {
		defer erows.Close()
		for erows.Next() {
			var e model.TimeEntry
			var dateStr, tags string
			var billed, highlight, blocker int
			if err := erows.Scan(&e.ID, &e.ClientID, &e.ProjectID, &dateStr, &e.Description, &e.Minutes, &e.Rate, &billed,
				&e.Category, &e.Status, &highlight, &blocker, &tags); err == nil {
				e.Date, _ = time.Parse(time.RFC3339, dateStr)
				e.Billed = billed != 0
				e.Highlight = highlight != 0
				e.Blocker = blocker != 0
				e.Tags = model.ParseTags(tags)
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

// DeleteClient removes a client; its projects and entries cascade-delete.
func (s *Store) DeleteClient(id string) error {
	_, err := s.db.Exec(`DELETE FROM clients WHERE id=?`, id)
	return err
}

// --- Projects ---

// AddProject inserts a new project and returns it with a generated ID.
func (s *Store) AddProject(p model.Project) (model.Project, error) {
	p.ID = newID()
	_, err := s.db.Exec(
		`INSERT INTO projects(id,client_id,name,description,status) VALUES(?,?,?,?,?)`,
		p.ID, p.ClientID, p.Name, p.Description, p.Status)
	return p, err
}

// UpdateProject updates a project matched by ID.
func (s *Store) UpdateProject(p model.Project) error {
	res, err := s.db.Exec(
		`UPDATE projects SET client_id=?,name=?,description=?,status=? WHERE id=?`,
		p.ClientID, p.Name, p.Description, p.Status, p.ID)
	return checkAffected(res, err, "project not found")
}

// DeleteProject removes a project. Its entries are kept but detached (their
// project_id is cleared) so no journal history is lost.
func (s *Store) DeleteProject(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE entries SET project_id='' WHERE project_id=?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM projects WHERE id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Entries ---

// AddEntry inserts a new entry and returns it with a generated ID.
func (s *Store) AddEntry(e model.TimeEntry) (model.TimeEntry, error) {
	e.ID = newID()
	_, err := s.db.Exec(
		`INSERT INTO entries(id,client_id,project_id,date,description,minutes,rate,billed,category,status,highlight,blocker,tags)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		e.ID, e.ClientID, e.ProjectID, e.Date.Format(time.RFC3339), e.Description, e.Minutes, e.Rate, boolToInt(e.Billed),
		e.Category, e.Status, boolToInt(e.Highlight), boolToInt(e.Blocker), model.TagsString(e.Tags))
	return e, err
}

// UpdateEntry updates an entry matched by ID.
func (s *Store) UpdateEntry(e model.TimeEntry) error {
	res, err := s.db.Exec(
		`UPDATE entries SET client_id=?,project_id=?,date=?,description=?,minutes=?,rate=?,billed=?,category=?,status=?,highlight=?,blocker=?,tags=? WHERE id=?`,
		e.ClientID, e.ProjectID, e.Date.Format(time.RFC3339), e.Description, e.Minutes, e.Rate, boolToInt(e.Billed),
		e.Category, e.Status, boolToInt(e.Highlight), boolToInt(e.Blocker), model.TagsString(e.Tags), e.ID)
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
