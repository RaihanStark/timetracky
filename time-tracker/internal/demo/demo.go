// Package demo seeds a store with realistic sample data so the app can be
// explored with a fully populated journal, projects, and reports.
package demo

import (
	"time"

	"timetracker/internal/model"
	"timetracker/internal/store"
)

// Seed populates the store with sample clients, projects, and journal entries.
// It is a no-op when the store already contains clients, so it never overwrites
// existing data.
func Seed(s *store.Store) error {
	if len(s.Snapshot().Clients) > 0 {
		return nil
	}

	now := time.Now()
	// Anchor entries to 9am local so day grouping ("Today"/"Yesterday") is clean.
	base := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, time.Local)
	day := func(offset, hour int) time.Time {
		return base.AddDate(0, 0, -offset).Add(time.Duration(hour) * time.Hour)
	}

	nw, err := s.AddClient(model.Client{Name: "Northwind Trading", Email: "ap@northwind.example", HourlyRate: 95, Currency: "USD"})
	if err != nil {
		return err
	}
	lh, err := s.AddClient(model.Client{Name: "Lumen Health", Email: "accounts@lumen.example", HourlyRate: 120, Currency: "USD"})
	if err != nil {
		return err
	}
	bs, err := s.AddClient(model.Client{Name: "Beacon Studio", Email: "hello@beacon.example", HourlyRate: 80, Currency: "EUR"})
	if err != nil {
		return err
	}

	nwBilling, err := s.AddProject(model.Project{ClientID: nw.ID, Name: "Billing Revamp", Status: "Active", Description: "Replace the legacy invoicing flow"})
	if err != nil {
		return err
	}
	nwMobile, err := s.AddProject(model.Project{ClientID: nw.ID, Name: "Mobile App", Status: "Active", Description: "iOS/Android companion app"})
	if err != nil {
		return err
	}
	lhPortal, err := s.AddProject(model.Project{ClientID: lh.ID, Name: "Patient Portal", Status: "Active", Description: "Self-service portal for patients"})
	if err != nil {
		return err
	}
	lhMigration, err := s.AddProject(model.Project{ClientID: lh.ID, Name: "Data Migration", Status: "On hold", Description: "Legacy records import"})
	if err != nil {
		return err
	}
	bsSite, err := s.AddProject(model.Project{ClientID: bs.ID, Name: "Brand Site", Status: "Active", Description: "Marketing website rebuild"})
	if err != nil {
		return err
	}

	entries := []model.TimeEntry{
		// --- Northwind: Billing Revamp (USD 95) ---
		{ClientID: nw.ID, ProjectID: nwBilling.ID, Date: day(0, 0), Minutes: 90, Rate: 95, Description: "Wire up Stripe webhook handling for failed payments", Category: "Feature", Status: "In progress", Highlight: true, Tags: []string{"stripe", "webhooks"}},
		{ClientID: nw.ID, ProjectID: nwBilling.ID, Date: day(0, 5), Minutes: 30, Rate: 95, Description: "Standup and sprint planning", Category: "Meeting", Status: "Done", Tags: []string{"standup"}},
		{ClientID: nw.ID, ProjectID: nwBilling.ID, Date: day(1, 0), Minutes: 75, Rate: 95, Description: "Debug proration math on mid-cycle plan upgrades", Category: "Bug", Status: "Blocked", Blocker: true, Tags: []string{"billing", "proration"}},
		{ClientID: nw.ID, ProjectID: nwBilling.ID, Date: day(3, 0), Minutes: 120, Rate: 95, Description: "Invoice PDF template redesign", Category: "Feature", Status: "Done", Highlight: true},
		{ClientID: nw.ID, ProjectID: nwBilling.ID, Date: day(8, 0), Minutes: 180, Rate: 95, Description: "Set up billing data model and migrations", Category: "Feature", Status: "Done", Billed: true, Tags: []string{"schema"}},

		// --- Northwind: Mobile App (USD 95) ---
		{ClientID: nw.ID, ProjectID: nwMobile.ID, Date: day(2, 0), Minutes: 60, Rate: 95, Description: "Push notification spike (FCM vs APNs)", Category: "Research", Status: "In progress", Tags: []string{"fcm", "push"}},
		{ClientID: nw.ID, ProjectID: nwMobile.ID, Date: day(5, 0), Minutes: 45, Rate: 95, Description: "Fix crash on cold start (Android 14)", Category: "Bug", Status: "Done", Tags: []string{"android", "crash"}},
		{ClientID: nw.ID, ProjectID: nwMobile.ID, Date: day(10, 0), Minutes: 90, Rate: 95, Description: "App store release prep and screenshots", Category: "Ops", Status: "Done", Billed: true},

		// --- Lumen Health: Patient Portal (USD 120) ---
		{ClientID: lh.ID, ProjectID: lhPortal.ID, Date: day(0, 2), Minutes: 120, Rate: 120, Description: "Accessibility audit fixes (WCAG AA)", Category: "Review", Status: "In progress", Tags: []string{"a11y"}},
		{ClientID: lh.ID, ProjectID: lhPortal.ID, Date: day(1, 3), Minutes: 150, Rate: 120, Description: "Appointment booking flow", Category: "Feature", Status: "In progress", Highlight: true, Tags: []string{"scheduling"}},
		{ClientID: lh.ID, ProjectID: lhPortal.ID, Date: day(4, 0), Minutes: 60, Rate: 120, Description: "Client demo and feedback session", Category: "Meeting", Status: "Done", Highlight: true},
		{ClientID: lh.ID, ProjectID: lhPortal.ID, Date: day(6, 0), Minutes: 15, Rate: 120, Description: "Blocked: waiting on API keys from client IT", Category: "Ops", Status: "Blocked", Blocker: true, Tags: []string{"blocked"}},
		{ClientID: lh.ID, ProjectID: lhPortal.ID, Date: day(9, 0), Minutes: 210, Rate: 120, Description: "SSO integration with hospital identity provider", Category: "Feature", Status: "Done", Billed: true, Tags: []string{"sso", "saml"}},

		// --- Lumen Health: Data Migration (USD 120) ---
		{ClientID: lh.ID, ProjectID: lhMigration.ID, Date: day(7, 0), Minutes: 90, Rate: 120, Description: "Draft migration plan for legacy records", Category: "Research", Status: "Done", Tags: []string{"migration"}},

		// --- Beacon Studio: Brand Site (EUR 80) ---
		{ClientID: bs.ID, ProjectID: bsSite.ID, Date: day(0, 3), Minutes: 75, Rate: 80, Description: "Homepage hero animation", Category: "Feature", Status: "Done", Highlight: true, Tags: []string{"frontend", "motion"}},
		{ClientID: bs.ID, ProjectID: bsSite.ID, Date: day(2, 2), Minutes: 45, Rate: 80, Description: "Content review with copywriter", Category: "Meeting", Status: "Done"},
		{ClientID: bs.ID, ProjectID: bsSite.ID, Date: day(3, 2), Minutes: 60, Rate: 80, Description: "Lighthouse performance pass", Category: "Ops", Status: "In progress", Tags: []string{"perf", "seo"}},
		{ClientID: bs.ID, ProjectID: bsSite.ID, Date: day(5, 2), Minutes: 90, Rate: 80, Description: "CMS field wiring for case studies", Category: "Feature", Status: "Done"},
		{ClientID: bs.ID, ProjectID: bsSite.ID, Date: day(11, 0), Minutes: 150, Rate: 80, Description: "Initial design system setup", Category: "Feature", Status: "Done", Billed: true, Tags: []string{"design-system"}},
		{ClientID: bs.ID, ProjectID: bsSite.ID, Date: day(12, 0), Minutes: 120, Rate: 80, Description: "Kickoff workshop", Category: "Meeting", Status: "Done", Billed: true},

		// An unassigned entry (no project) to show that path renders too.
		{ClientID: nw.ID, Date: day(1, 6), Minutes: 25, Rate: 95, Description: "Weekly invoice + admin", Category: "Ops", Status: "Done"},
	}

	for _, e := range entries {
		if _, err := s.AddEntry(e); err != nil {
			return err
		}
	}
	return nil
}
