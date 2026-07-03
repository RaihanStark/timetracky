package report

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"timetracker/internal/model"
)

func TestBuildWeekly(t *testing.T) {
	c := model.Client{ID: "c1", Name: "Acme Co", Currency: "USD"}
	// Week of Mon 2026-06-01 .. Sun 2026-06-07.
	weekStart := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	entries := []model.TimeEntry{
		{ClientID: "c1", ProjectID: "p1", Date: day(2026, 6, 1), Minutes: 60, Rate: 100, Category: "Feature", Description: "Build login", Highlight: true, Status: "Done"},
		{ClientID: "c1", ProjectID: "p1", Date: day(2026, 6, 1), Minutes: 30, Rate: 100, Category: "Bug", Description: "Fix crash", Status: "In progress"},
		{ClientID: "c1", ProjectID: "p2", Date: day(2026, 6, 3), Minutes: 120, Rate: 100, Category: "Feature", Description: "Payments", Blocker: true, Status: "Blocked"},
		// Out of week — must be excluded.
		{ClientID: "c1", ProjectID: "p1", Date: day(2026, 6, 9), Minutes: 999, Rate: 100, Description: "next week"},
		// Different client — excluded.
		{ClientID: "c2", Date: day(2026, 6, 2), Minutes: 45, Rate: 100, Description: "other"},
	}

	r := BuildWeekly(c, nil, entries, weekStart, "Ship the billing page")

	if r.TotalMinutes != 210 { // 60 + 30 + 120
		t.Fatalf("TotalMinutes=%d want 210", r.TotalMinutes)
	}
	if r.Total != 350 { // 1h+0.5h+2h = 3.5h * 100
		t.Fatalf("Total=%v want 350", r.Total)
	}
	if len(r.ByDay) != 2 {
		t.Fatalf("ByDay=%d want 2 days", len(r.ByDay))
	}
	if r.ByDay[0].Minutes != 90 { // 2026-06-01 has 60+30
		t.Fatalf("day0 minutes=%d want 90", r.ByDay[0].Minutes)
	}
	// Categories ordered by time desc: Feature (180) before Bug (30).
	if len(r.ByCategory) != 2 || r.ByCategory[0].Category != "Feature" || r.ByCategory[0].Minutes != 180 {
		t.Fatalf("ByCategory wrong: %+v", r.ByCategory)
	}
	if len(r.Highlights) != 1 || r.Highlights[0].Description != "Build login" {
		t.Fatalf("Highlights wrong: %+v", r.Highlights)
	}
	if len(r.Blockers) != 1 || r.Blockers[0].Description != "Payments" {
		t.Fatalf("Blockers wrong: %+v", r.Blockers)
	}
	// Carry-over = In progress + Blocked (Fix crash, Payments).
	if len(r.CarryOver) != 2 {
		t.Fatalf("CarryOver=%d want 2", len(r.CarryOver))
	}
	if r.PlanNotes != "Ship the billing page" {
		t.Fatalf("PlanNotes=%q", r.PlanNotes)
	}
	if !strings.Contains(r.Text(), "WEEKLY PROGRESS REPORT") {
		t.Fatal("Text() missing header")
	}

	b, err := r.PDF()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("%PDF")) || len(b) < 800 {
		t.Fatalf("PDF invalid: %d bytes", len(b))
	}
}

func TestBuildWeeklyProjectFilter(t *testing.T) {
	c := model.Client{ID: "c1", Name: "Acme", Currency: "USD"}
	weekStart := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	entries := []model.TimeEntry{
		{ClientID: "c1", ProjectID: "p1", Date: day(2026, 6, 2), Minutes: 60, Rate: 100},
		{ClientID: "c1", ProjectID: "p2", Date: day(2026, 6, 2), Minutes: 30, Rate: 100},
	}
	proj := &model.Project{ID: "p1", ClientID: "c1", Name: "Website"}
	r := BuildWeekly(c, proj, entries, weekStart, "")
	if r.TotalMinutes != 60 {
		t.Fatalf("project-filtered TotalMinutes=%d want 60", r.TotalMinutes)
	}
}

func TestWeekStartFor(t *testing.T) {
	// 2026-06-03 is a Wednesday; its week starts Monday 2026-06-01.
	got := WeekStartFor(time.Date(2026, 6, 3, 15, 0, 0, 0, time.Local))
	want := time.Date(2026, 6, 1, 0, 0, 0, 0, time.Local)
	if !got.Equal(want) {
		t.Fatalf("WeekStartFor=%v want %v", got, want)
	}
}

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.Local)
}
