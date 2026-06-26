package report

import (
	"bytes"
	"testing"
	"time"

	"timetracker/internal/model"
)

func TestPDF(t *testing.T) {
	c := model.Client{ID: "c1", Name: "Acme Co", Email: "ap@acme.com", Currency: "USD"}
	entries := []model.TimeEntry{
		{ClientID: "c1", Date: time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), Description: "Design review and a fairly long description that should wrap across the cell width nicely", Minutes: 90, Rate: 100},
		{ClientID: "c1", Date: time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC), Description: "Implementation", Minutes: 150, Rate: 100},
	}
	r := Build(c, entries, time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 6, 30, 0, 0, 0, 0, time.UTC), false)
	if len(r.Lines) != 2 || r.TotalMinutes != 240 {
		t.Fatalf("build wrong: %d lines %d min", len(r.Lines), r.TotalMinutes)
	}
	if r.Total != 400 {
		t.Fatalf("total=%v want 400", r.Total)
	}
	b, err := r.PDF()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF")) {
		t.Fatalf("not a PDF, starts with %q", b[:8])
	}
	if len(b) < 800 {
		t.Fatalf("pdf suspiciously small: %d bytes", len(b))
	}
	t.Logf("PDF generated: %d bytes", len(b))
}
