package ui

import (
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"timetracker/internal/model"
	"timetracker/internal/store"
)

// TestBuildSmoke wires the whole UI against a populated store using Fyne's
// headless test driver, ensuring every tab builder and refresh callback runs
// without panicking on journal entries that carry the new project/category/
// status/highlight/tag fields.
func TestBuildSmoke(t *testing.T) {
	dir := t.TempDir()
	s, err := store.Open(filepath.Join(dir, "data.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	c, err := s.AddClient(model.Client{Name: "Acme", HourlyRate: 100, Currency: "USD"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.AddProject(model.Project{ClientID: c.ID, Name: "Website", Status: "Active"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AddEntry(model.TimeEntry{
		ClientID: c.ID, ProjectID: p.ID, Date: time.Now(), Minutes: 90, Rate: 100,
		Description: "Build the login flow", Category: "Feature", Status: "In progress",
		Highlight: true, Tags: []string{"auth", "api"},
	}); err != nil {
		t.Fatal(err)
	}

	app := test.NewApp()
	defer app.Quit()
	w := app.NewWindow("smoke")

	u := New(s, w)
	w.SetContent(u.Build()) // builds all tabs and runs refreshAll()
	u.refreshAll()          // second pass to exercise refreshers with data present

	// Exercise the journal feed's card renderer directly with an enriched entry.
	u.entryCard(s.Snapshot(), s.Snapshot().Entries[0])
}
