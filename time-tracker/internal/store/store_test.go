package store

import (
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
