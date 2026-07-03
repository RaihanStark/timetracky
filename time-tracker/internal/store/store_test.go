package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"timetracker/internal/model"
)

func TestCRUD(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	c, err := s.AddClient(model.Client{Name: "Acme", HourlyRate: 100, Currency: "USD"})
	if err != nil || c.ID == "" {
		t.Fatalf("AddClient: %v", err)
	}
	e, err := s.AddEntry(model.TimeEntry{ClientID: c.ID, Date: time.Now(), Minutes: 90, Rate: 100, Description: "work"})
	if err != nil {
		t.Fatalf("AddEntry: %v", err)
	}
	snap := s.Snapshot()
	if len(snap.Clients) != 1 || len(snap.Entries) != 1 {
		t.Fatalf("snapshot wrong: %d clients %d entries", len(snap.Clients), len(snap.Entries))
	}
	if got := snap.Entries[0].Amount(); got != 150 {
		t.Fatalf("amount=%v want 150", got)
	}
	// MarkBilled
	if err := s.MarkBilled(map[string]bool{e.ID: true}, true); err != nil {
		t.Fatal(err)
	}
	if !s.Snapshot().Entries[0].Billed {
		t.Fatal("not marked billed")
	}
	// Cascade delete
	if err := s.DeleteClient(c.ID); err != nil {
		t.Fatal(err)
	}
	if snap := s.Snapshot(); len(snap.Clients) != 0 || len(snap.Entries) != 0 {
		t.Fatalf("cascade failed: %d clients %d entries", len(snap.Clients), len(snap.Entries))
	}
}

func TestProjectCRUDAndDetach(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	c, err := s.AddClient(model.Client{Name: "Acme", HourlyRate: 100, Currency: "USD"})
	if err != nil {
		t.Fatalf("AddClient: %v", err)
	}
	p, err := s.AddProject(model.Project{ClientID: c.ID, Name: "Website", Status: "Active"})
	if err != nil || p.ID == "" {
		t.Fatalf("AddProject: %v", err)
	}
	e, err := s.AddEntry(model.TimeEntry{
		ClientID: c.ID, ProjectID: p.ID, Date: time.Now(), Minutes: 60, Rate: 100,
		Description: "work", Category: "Feature", Status: "In progress",
		Highlight: true, Blocker: false, Tags: []string{"api", "auth"},
	})
	if err != nil {
		t.Fatalf("AddEntry: %v", err)
	}

	snap := s.Snapshot()
	if len(snap.Projects) != 1 {
		t.Fatalf("projects=%d want 1", len(snap.Projects))
	}
	got := snap.Entries[0]
	if got.ProjectID != p.ID || got.Category != "Feature" || got.Status != "In progress" ||
		!got.Highlight || got.Blocker || len(got.Tags) != 2 {
		t.Fatalf("entry round-trip lost fields: %+v", got)
	}

	// Deleting the project keeps the entry but clears its project link.
	if err := s.DeleteProject(p.ID); err != nil {
		t.Fatalf("DeleteProject: %v", err)
	}
	snap = s.Snapshot()
	if len(snap.Projects) != 0 {
		t.Fatalf("project not deleted: %d", len(snap.Projects))
	}
	if len(snap.Entries) != 1 || snap.Entries[0].ProjectID != "" {
		t.Fatalf("entry not detached: %+v", snap.Entries)
	}
	_ = e
}

// TestMigrateLegacyDB builds a database with the pre-pivot entries schema (no
// journaling columns) and confirms Open() migrates it so Snapshot works.
func TestMigrateLegacyDB(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.db")

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	stmts := []string{
		`CREATE TABLE clients (id TEXT PRIMARY KEY, name TEXT NOT NULL, email TEXT DEFAULT '', hourly_rate REAL DEFAULT 0, currency TEXT DEFAULT 'USD')`,
		`CREATE TABLE entries (id TEXT PRIMARY KEY, client_id TEXT NOT NULL, date TEXT NOT NULL, description TEXT DEFAULT '', minutes INTEGER DEFAULT 0, rate REAL DEFAULT 0, billed INTEGER DEFAULT 0)`,
		`INSERT INTO clients(id,name,email,hourly_rate,currency) VALUES('c1','Old Co','','75','USD')`,
		`INSERT INTO entries(id,client_id,date,description,minutes,rate,billed) VALUES('e1','c1','2026-01-05T00:00:00Z','legacy work',120,75,0)`,
	}
	for _, q := range stmts {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("legacy setup %q: %v", q, err)
		}
	}
	db.Close()

	s, err := Open(path)
	if err != nil {
		t.Fatalf("Open legacy: %v", err)
	}
	defer s.Close()

	snap := s.Snapshot()
	if len(snap.Entries) != 1 {
		t.Fatalf("entries=%d want 1", len(snap.Entries))
	}
	e := snap.Entries[0]
	if e.Description != "legacy work" || e.Minutes != 120 {
		t.Fatalf("legacy entry not preserved: %+v", e)
	}
	if e.ProjectID != "" || e.Category != "" || len(e.Tags) != 0 {
		t.Fatalf("migrated defaults wrong: %+v", e)
	}
	// New columns are usable: writing journaling fields must succeed post-migration.
	e.Category = "Bug"
	e.Highlight = true
	if err := s.UpdateEntry(e); err != nil {
		t.Fatalf("UpdateEntry after migrate: %v", err)
	}
	if got := s.Snapshot().Entries[0]; got.Category != "Bug" || !got.Highlight {
		t.Fatalf("post-migrate update lost fields: %+v", got)
	}
}

func TestJSONImport(t *testing.T) {
	dir := t.TempDir()
	js := `{"clients":[{"id":"c1","name":"Old","hourly_rate":50,"currency":"EUR"}],` +
		`"entries":[{"id":"e1","client_id":"c1","date":"2026-01-02T00:00:00Z","minutes":60,"rate":50}]}`
	if err := os.WriteFile(filepath.Join(dir, "data.json"), []byte(js), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Open(filepath.Join(dir, "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	snap := s.Snapshot()
	if len(snap.Clients) != 1 || snap.Clients[0].Name != "Old" {
		t.Fatalf("import clients failed: %+v", snap.Clients)
	}
	if len(snap.Entries) != 1 || snap.Entries[0].Minutes != 60 {
		t.Fatalf("import entries failed: %+v", snap.Entries)
	}
	if _, err := os.Stat(filepath.Join(dir, "data.json.imported")); err != nil {
		t.Fatalf("json not renamed: %v", err)
	}
}
