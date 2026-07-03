package report

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"

	"timetracker/internal/model"
)

// WeeklyLine is a single journal entry as it appears on a weekly report.
type WeeklyLine struct {
	Date        time.Time
	Category    string
	Status      string
	Description string
	Minutes     int
	Highlight   bool
	Blocker     bool
}

// DayBucket groups the work done on one calendar day.
type DayBucket struct {
	Date    time.Time
	Minutes int
	Lines   []WeeklyLine
}

// CatBucket is the total time spent in one category over the week.
type CatBucket struct {
	Category string
	Minutes  int
}

// WeeklyReport is a client-facing progress summary for a single week.
type WeeklyReport struct {
	Client       model.Client
	Project      *model.Project // nil == all projects for the client
	WeekStart    time.Time      // inclusive, midnight
	WeekEnd      time.Time      // exclusive (WeekStart + 7 days)
	TotalMinutes int
	Total        float64 // billable amount for the week
	ByDay        []DayBucket
	ByCategory   []CatBucket
	Highlights   []WeeklyLine
	Blockers     []WeeklyLine
	CarryOver    []WeeklyLine // work still In progress / Blocked
	PlanNotes    string       // free-text "coming up next", provided by the user
	Number       string
	GeneratedOn  time.Time
}

// WeekStartFor returns the Monday (local midnight) of the week containing t.
func WeekStartFor(t time.Time) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
	offset := (int(d.Weekday()) + 6) % 7 // days since Monday
	return d.AddDate(0, 0, -offset)
}

// BuildWeekly assembles a weekly report for entries belonging to client (and, if
// project is non-nil, to that project) during the week starting at weekStart.
// planNotes is the user-authored "coming up next" text.
func BuildWeekly(client model.Client, project *model.Project, entries []model.TimeEntry, weekStart time.Time, planNotes string) WeeklyReport {
	start := time.Date(weekStart.Year(), weekStart.Month(), weekStart.Day(), 0, 0, 0, 0, time.Local)
	end := start.AddDate(0, 0, 7)
	r := WeeklyReport{
		Client:      client,
		Project:     project,
		WeekStart:   start,
		WeekEnd:     end,
		PlanNotes:   strings.TrimSpace(planNotes),
		GeneratedOn: time.Now(),
	}

	dayIdx := map[string]int{}
	catMin := map[string]int{}
	var catOrder []string

	for _, e := range entries {
		if e.ClientID != client.ID {
			continue
		}
		if project != nil && e.ProjectID != project.ID {
			continue
		}
		if e.Date.Before(start) || !e.Date.Before(end) {
			continue
		}
		line := WeeklyLine{
			Date:        e.Date,
			Category:    e.Category,
			Status:      e.Status,
			Description: e.Description,
			Minutes:     e.Minutes,
			Highlight:   e.Highlight,
			Blocker:     e.Blocker,
		}
		r.TotalMinutes += e.Minutes
		r.Total += e.Amount()

		key := e.Date.Format("2006-01-02")
		if idx, ok := dayIdx[key]; ok {
			r.ByDay[idx].Minutes += e.Minutes
			r.ByDay[idx].Lines = append(r.ByDay[idx].Lines, line)
		} else {
			dayIdx[key] = len(r.ByDay)
			r.ByDay = append(r.ByDay, DayBucket{
				Date:    time.Date(e.Date.Year(), e.Date.Month(), e.Date.Day(), 0, 0, 0, 0, time.Local),
				Minutes: e.Minutes,
				Lines:   []WeeklyLine{line},
			})
		}

		cat := e.Category
		if cat == "" {
			cat = "Uncategorized"
		}
		if _, ok := catMin[cat]; !ok {
			catOrder = append(catOrder, cat)
		}
		catMin[cat] += e.Minutes

		if e.Highlight {
			r.Highlights = append(r.Highlights, line)
		}
		if e.Blocker {
			r.Blockers = append(r.Blockers, line)
		}
		if e.Status == "In progress" || e.Status == "Blocked" {
			r.CarryOver = append(r.CarryOver, line)
		}
	}

	sort.Slice(r.ByDay, func(i, j int) bool { return r.ByDay[i].Date.Before(r.ByDay[j].Date) })
	for _, b := range r.ByDay {
		sort.SliceStable(b.Lines, func(i, j int) bool { return b.Lines[i].Date.Before(b.Lines[j].Date) })
	}
	// Categories ordered by time spent, descending.
	sort.SliceStable(catOrder, func(i, j int) bool { return catMin[catOrder[i]] > catMin[catOrder[j]] })
	for _, c := range catOrder {
		r.ByCategory = append(r.ByCategory, CatBucket{Category: c, Minutes: catMin[c]})
	}

	r.Number = fmt.Sprintf("WK-%s", start.Format("20060102"))
	return r
}

func (r WeeklyReport) hours() float64 { return float64(r.TotalMinutes) / 60.0 }

// scopeLabel is the project name, or "All projects" when unscoped.
func (r WeeklyReport) scopeLabel() string {
	if r.Project != nil {
		return r.Project.Name
	}
	return "All projects"
}

// Text renders the weekly report as a monospaced plain-text document.
func (r WeeklyReport) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "WEEKLY PROGRESS REPORT  %s\n", r.Number)
	fmt.Fprintf(&b, "Client:  %s\n", r.Client.Name)
	fmt.Fprintf(&b, "Project: %s\n", r.scopeLabel())
	fmt.Fprintf(&b, "Week of: %s  to  %s\n",
		r.WeekStart.Format("2 Jan 2006"), r.WeekEnd.AddDate(0, 0, -1).Format("2 Jan 2006"))
	fmt.Fprintf(&b, "Generated: %s\n\n", r.GeneratedOn.Format("2006-01-02"))

	b.WriteString(strings.Repeat("-", 60) + "\n")
	fmt.Fprintf(&b, "TIME THIS WEEK: %s\n", model.FormatDuration(r.TotalMinutes))
	b.WriteString(strings.Repeat("-", 60) + "\n")
	for _, c := range r.ByCategory {
		fmt.Fprintf(&b, "  %-16s %s\n", c.Category, model.FormatDuration(c.Minutes))
	}
	b.WriteString("\n")

	b.WriteString("PROGRESS\n")
	if len(r.ByDay) == 0 {
		b.WriteString("  (no entries logged this week)\n")
	}
	for _, d := range r.ByDay {
		fmt.Fprintf(&b, "  %s  (%s)\n", d.Date.Format("Mon 2 Jan"), model.FormatDuration(d.Minutes))
		for _, l := range d.Lines {
			desc := l.Description
			if desc == "" {
				desc = "(no description)"
			}
			marker := " "
			if l.Highlight {
				marker = "*"
			}
			if l.Blocker {
				marker = "!"
			}
			tag := ""
			if l.Category != "" {
				tag = " [" + l.Category + "]"
			}
			fmt.Fprintf(&b, "    %s %s%s\n", marker, desc, tag)
		}
	}
	b.WriteString("\n")

	writeSection := func(title string, lines []WeeklyLine) {
		fmt.Fprintf(&b, "%s\n", title)
		if len(lines) == 0 {
			b.WriteString("  (none)\n")
		}
		for _, l := range lines {
			desc := l.Description
			if desc == "" {
				desc = "(no description)"
			}
			fmt.Fprintf(&b, "  - %s\n", desc)
		}
		b.WriteString("\n")
	}
	writeSection("HIGHLIGHTS", r.Highlights)
	writeSection("BLOCKERS", r.Blockers)

	b.WriteString("COMING UP NEXT\n")
	if r.PlanNotes != "" {
		for _, ln := range strings.Split(r.PlanNotes, "\n") {
			fmt.Fprintf(&b, "  %s\n", ln)
		}
	}
	if len(r.CarryOver) > 0 {
		b.WriteString("  Carrying over:\n")
		for _, l := range r.CarryOver {
			desc := l.Description
			if desc == "" {
				desc = "(no description)"
			}
			fmt.Fprintf(&b, "    - %s (%s)\n", desc, l.Status)
		}
	}
	if r.PlanNotes == "" && len(r.CarryOver) == 0 {
		b.WriteString("  (nothing noted)\n")
	}
	b.WriteString("\n")
	fmt.Fprintf(&b, "Billable this week: %s\n", model.FormatMoney(r.Total, r.Client.Currency))
	return b.String()
}

// PDF renders the weekly report as a branded PDF document.
func (r WeeklyReport) PDF() ([]byte, error) {
	cur := r.Client.Currency
	if cur == "" {
		cur = "USD"
	}
	const (
		brandR, brandG, brandB = 91, 91, 214
		tintR, tintG, tintB    = 238, 239, 251
		grayR, grayG, grayB    = 110, 110, 122
		warnR, warnG, warnB    = 190, 90, 40
	)

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 16, 15)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	pdf.SetFooterFunc(func() {
		pdf.SetY(-15)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(grayR, grayG, grayB)
		pdf.CellFormat(0, 5, tr("Generated by Timetracky"), "", 0, "C", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	})

	// Header band.
	pdf.SetFillColor(brandR, brandG, brandB)
	pdf.Rect(0, 0, 210, 32, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetXY(15, 9)
	pdf.SetFont("Helvetica", "B", 22)
	pdf.CellFormat(0, 10, "Weekly Progress Report", "", 1, "L", false, 0, "")
	pdf.SetX(15)
	pdf.SetFont("Helvetica", "", 10)
	pdf.CellFormat(0, 6, tr(fmt.Sprintf("Week of %s  -  %s",
		r.WeekStart.Format("2 Jan 2006"), r.WeekEnd.AddDate(0, 0, -1).Format("2 Jan 2006"))),
		"", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.SetY(42)

	// Client / project + total time.
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetTextColor(grayR, grayG, grayB)
	pdf.CellFormat(120, 5, "CLIENT / PROJECT", "", 0, "L", false, 0, "")
	pdf.CellFormat(0, 5, "TIME THIS WEEK", "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(120, 6, tr(r.Client.Name+"  -  "+r.scopeLabel()), "", 0, "L", false, 0, "")
	pdf.SetTextColor(brandR, brandG, brandB)
	pdf.CellFormat(0, 6, tr(fmt.Sprintf("%s  (%.2f h)", model.FormatDuration(r.TotalMinutes), r.hours())),
		"", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(6)

	sectionTitle := func(s string) {
		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetTextColor(brandR, brandG, brandB)
		pdf.CellFormat(0, 7, tr(s), "", 1, "L", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	}
	bullet := func(text string, color3 [3]int) {
		if text == "" {
			text = "(no description)"
		}
		pdf.SetFont("Helvetica", "", 10)
		pdf.SetTextColor(color3[0], color3[1], color3[2])
		x := pdf.GetX()
		pdf.CellFormat(5, 5, tr("-"), "", 0, "L", false, 0, "")
		pdf.SetX(x + 5)
		pdf.MultiCell(0, 5, tr(text), "", "L", false)
		pdf.SetTextColor(0, 0, 0)
	}

	// Time by category.
	if len(r.ByCategory) > 0 {
		sectionTitle("Time by category")
		pdf.SetFont("Helvetica", "", 10)
		for _, c := range r.ByCategory {
			pdf.CellFormat(60, 5, tr(c.Category), "", 0, "L", false, 0, "")
			pdf.CellFormat(0, 5, model.FormatDuration(c.Minutes), "", 1, "L", false, 0, "")
		}
		pdf.Ln(3)
	}

	// Progress by day.
	sectionTitle("Progress")
	if len(r.ByDay) == 0 {
		pdf.SetFont("Helvetica", "I", 10)
		pdf.SetTextColor(grayR, grayG, grayB)
		pdf.CellFormat(0, 5, "No entries logged this week.", "", 1, "L", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	}
	for _, d := range r.ByDay {
		pdf.SetFont("Helvetica", "B", 10)
		pdf.SetFillColor(tintR, tintG, tintB)
		pdf.CellFormat(0, 6, tr(fmt.Sprintf("%s  (%s)", d.Date.Format("Monday 2 Jan"), model.FormatDuration(d.Minutes))),
			"", 1, "L", true, 0, "")
		for _, l := range d.Lines {
			desc := l.Description
			if l.Category != "" {
				desc += "  [" + l.Category + "]"
			}
			c := [3]int{0, 0, 0}
			if l.Blocker {
				c = [3]int{warnR, warnG, warnB}
			}
			bullet(desc, c)
		}
		pdf.Ln(1)
	}
	pdf.Ln(2)

	// Highlights.
	sectionTitle("Highlights")
	if len(r.Highlights) == 0 {
		pdf.SetFont("Helvetica", "I", 10)
		pdf.SetTextColor(grayR, grayG, grayB)
		pdf.CellFormat(0, 5, "None this week.", "", 1, "L", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	}
	for _, l := range r.Highlights {
		bullet(l.Description, [3]int{brandR, brandG, brandB})
	}
	pdf.Ln(2)

	// Blockers.
	sectionTitle("Blockers")
	if len(r.Blockers) == 0 {
		pdf.SetFont("Helvetica", "I", 10)
		pdf.SetTextColor(grayR, grayG, grayB)
		pdf.CellFormat(0, 5, "None this week.", "", 1, "L", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	}
	for _, l := range r.Blockers {
		bullet(l.Description, [3]int{warnR, warnG, warnB})
	}
	pdf.Ln(2)

	// Coming up next.
	sectionTitle("Coming up next")
	if r.PlanNotes != "" {
		pdf.SetFont("Helvetica", "", 10)
		pdf.MultiCell(0, 5, tr(r.PlanNotes), "", "L", false)
	}
	for _, l := range r.CarryOver {
		desc := l.Description
		if l.Status != "" {
			desc += "  (" + l.Status + ")"
		}
		bullet(desc, [3]int{grayR, grayG, grayB})
	}
	if r.PlanNotes == "" && len(r.CarryOver) == 0 {
		pdf.SetFont("Helvetica", "I", 10)
		pdf.SetTextColor(grayR, grayG, grayB)
		pdf.CellFormat(0, 5, "Nothing noted.", "", 1, "L", false, 0, "")
		pdf.SetTextColor(0, 0, 0)
	}

	pdf.Ln(4)
	pdf.SetDrawColor(tintR, tintG, tintB)
	pdf.SetFont("Helvetica", "", 9)
	pdf.SetTextColor(grayR, grayG, grayB)
	pdf.CellFormat(0, 6, tr(fmt.Sprintf("Billable this week: %s", model.FormatMoney(r.Total, cur))),
		"", 1, "R", false, 0, "")
	pdf.SetTextColor(0, 0, 0)

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
