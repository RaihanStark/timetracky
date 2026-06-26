// Package report builds time-tracking reports (for attaching to invoices)
// from time entries, rendering them as text or PDF.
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

// Line is a single billable row on a report.
type Line struct {
	Date        time.Time
	Description string
	Minutes     int
	Rate        float64
	Amount      float64
}

// Report is the computed time-tracking summary for one client over a range.
type Report struct {
	Client       model.Client
	From, To     time.Time
	Lines        []Line
	TotalMinutes int
	Total        float64
	Number       string
	GeneratedOn  time.Time
}

// Build assembles a report for entries belonging to client between from and to
// (inclusive). Pass onlyUnbilled to skip entries already marked billed.
func Build(client model.Client, entries []model.TimeEntry, from, to time.Time, onlyUnbilled bool) Report {
	r := Report{Client: client, From: from, To: to, GeneratedOn: time.Now()}
	for _, e := range entries {
		if e.ClientID != client.ID {
			continue
		}
		if onlyUnbilled && e.Billed {
			continue
		}
		if e.Date.Before(from) || e.Date.After(to) {
			continue
		}
		r.Lines = append(r.Lines, Line{
			Date:        e.Date,
			Description: e.Description,
			Minutes:     e.Minutes,
			Rate:        e.Rate,
			Amount:      e.Amount(),
		})
		r.TotalMinutes += e.Minutes
		r.Total += e.Amount()
	}
	sort.Slice(r.Lines, func(i, j int) bool {
		return r.Lines[i].Date.Before(r.Lines[j].Date)
	})
	r.Number = fmt.Sprintf("RPT-%s", r.GeneratedOn.Format("20060102-1504"))
	return r
}

func (r Report) hours() float64 { return float64(r.TotalMinutes) / 60.0 }

// Text renders the report as a monospaced plain-text document for previewing.
func (r Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "TIME TRACKING REPORT  %s\n", r.Number)
	fmt.Fprintf(&b, "Generated: %s\n", r.GeneratedOn.Format("2006-01-02"))
	fmt.Fprintf(&b, "Period:    %s  to  %s\n\n", r.From.Format("2006-01-02"), r.To.Format("2006-01-02"))
	fmt.Fprintf(&b, "Client: %s\n", r.Client.Name)
	if r.Client.Email != "" {
		fmt.Fprintf(&b, "        %s\n", r.Client.Email)
	}
	b.WriteString("\n")
	b.WriteString(strings.Repeat("-", 72) + "\n")
	fmt.Fprintf(&b, "%-12s %-32s %7s %8s %10s\n", "Date", "Description", "Hours", "Rate", "Amount")
	b.WriteString(strings.Repeat("-", 72) + "\n")
	for _, l := range r.Lines {
		desc := l.Description
		if len(desc) > 32 {
			desc = desc[:29] + "..."
		}
		fmt.Fprintf(&b, "%-12s %-32s %7.2f %8.2f %10.2f\n",
			l.Date.Format("2006-01-02"), desc,
			float64(l.Minutes)/60.0, l.Rate, l.Amount)
	}
	b.WriteString(strings.Repeat("-", 72) + "\n")
	fmt.Fprintf(&b, "%-12s %-32s %7.2f %8s %10.2f\n", "", "TOTAL", r.hours(), "", r.Total)
	b.WriteString("\n")
	fmt.Fprintf(&b, "Total billable: %s\n", model.FormatMoney(r.Total, r.Client.Currency))
	return b.String()
}

// PDF renders the report as a PDF document and returns the bytes.
func (r Report) PDF() ([]byte, error) {
	cur := r.Client.Currency
	if cur == "" {
		cur = "USD"
	}
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.AddPage()
	// fpdf's core fonts use Windows-1252; translate UTF-8 input so accented
	// characters and punctuation (•, —, é, …) render correctly.
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Title
	pdf.SetFont("Helvetica", "B", 20)
	pdf.CellFormat(0, 10, "Time Tracking Report", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	pdf.SetTextColor(110, 110, 110)
	pdf.CellFormat(0, 6, tr(fmt.Sprintf("%s  •  generated %s", r.Number, r.GeneratedOn.Format("2 Jan 2006"))), "", 1, "L", false, 0, "")
	pdf.SetTextColor(0, 0, 0)
	pdf.Ln(4)

	// Client + period block
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 6, tr(r.Client.Name), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 10)
	if r.Client.Email != "" {
		pdf.CellFormat(0, 5, tr(r.Client.Email), "", 1, "L", false, 0, "")
	}
	pdf.CellFormat(0, 5, tr(fmt.Sprintf("Period: %s — %s",
		r.From.Format("2 Jan 2006"), r.To.Format("2 Jan 2006"))), "", 1, "L", false, 0, "")
	pdf.Ln(4)

	// Table header
	const wDate, wHours, wRate, wAmount = 25.0, 20.0, 28.0, 30.0
	wDesc := 180.0 - (wDate + wHours + wRate + wAmount) // page width 210 - margins 30
	pdf.SetFillColor(240, 240, 240)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.CellFormat(wDate, 7, "Date", "1", 0, "L", true, 0, "")
	pdf.CellFormat(wDesc, 7, "Description", "1", 0, "L", true, 0, "")
	pdf.CellFormat(wHours, 7, "Hours", "1", 0, "R", true, 0, "")
	pdf.CellFormat(wRate, 7, "Rate", "1", 0, "R", true, 0, "")
	pdf.CellFormat(wAmount, 7, "Amount", "1", 1, "R", true, 0, "")

	// Rows
	pdf.SetFont("Helvetica", "", 9)
	for _, l := range r.Lines {
		desc := tr(l.Description)
		if desc == "" {
			desc = "-"
		}
		// MultiCell handles wrapping; compute row height from description.
		// SplitLines is byte-based and matches MultiCell's own algorithm.
		lines := pdf.SplitLines([]byte(desc), wDesc)
		rowH := 6.0 * float64(len(lines))
		if rowH < 6 {
			rowH = 6
		}
		_, y := pdf.GetXY()
		pdf.CellFormat(wDate, rowH, l.Date.Format("2006-01-02"), "1", 0, "L", false, 0, "")
		// description as multicell
		dx := pdf.GetX()
		pdf.MultiCell(wDesc, 6, desc, "1", "L", false)
		pdf.SetXY(dx+wDesc, y)
		pdf.CellFormat(wHours, rowH, fmt.Sprintf("%.2f", float64(l.Minutes)/60.0), "1", 0, "R", false, 0, "")
		pdf.CellFormat(wRate, rowH, fmt.Sprintf("%.2f", l.Rate), "1", 0, "R", false, 0, "")
		pdf.CellFormat(wAmount, rowH, fmt.Sprintf("%.2f", l.Amount), "1", 1, "R", false, 0, "")
	}

	// Total row
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(wDate+wDesc, 8, "TOTAL", "1", 0, "R", true, 0, "")
	pdf.CellFormat(wHours, 8, fmt.Sprintf("%.2f", r.hours()), "1", 0, "R", true, 0, "")
	pdf.CellFormat(wRate, 8, "", "1", 0, "R", true, 0, "")
	pdf.CellFormat(wAmount, 8, fmt.Sprintf("%.2f", r.Total), "1", 1, "R", true, 0, "")

	pdf.Ln(4)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(0, 7, tr(fmt.Sprintf("Total billable: %s", model.FormatMoney(r.Total, cur))), "", 1, "R", false, 0, "")

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
