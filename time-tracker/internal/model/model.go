// Package model defines the core data types for the time tracker.
package model

import (
	"fmt"
	"strings"
	"time"
)

// Client is a billable customer with a default hourly rate.
type Client struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Email      string  `json:"email"`
	HourlyRate float64 `json:"hourly_rate"`
	Currency   string  `json:"currency"`
}

// Project is a distinct body of work for a client. Journal entries hang off a
// project so progress and time can be reported per project.
type Project struct {
	ID          string `json:"id"`
	ClientID    string `json:"client_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"` // one of ProjectStatuses; "" == Active
}

// TimeEntry is a single manually-recorded block of work — the core unit of the
// work journal. It carries billing fields (minutes/rate/billed) plus journaling
// metadata (project, category, status, highlight/blocker flags, tags).
type TimeEntry struct {
	ID          string    `json:"id"`
	ClientID    string    `json:"client_id"`
	ProjectID   string    `json:"project_id"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Minutes     int       `json:"minutes"`
	// Rate is the hourly rate applied to this entry. It is snapshotted from
	// the client at creation time so later rate changes don't rewrite history.
	Rate   float64 `json:"rate"`
	Billed bool    `json:"billed"`
	// Journaling metadata.
	Category  string   `json:"category"`  // one of Categories, or ""
	Status    string   `json:"status"`    // one of EntryStatuses, or ""
	Highlight bool     `json:"highlight"` // surface to the client this week
	Blocker   bool     `json:"blocker"`   // needs attention / is blocked
	Tags      []string `json:"tags"`
}

// Categories are the selectable work types for a journal entry.
var Categories = []string{"Feature", "Bug", "Meeting", "Research", "Review", "Ops", "Other"}

// EntryStatuses are the selectable progress states for a journal entry.
var EntryStatuses = []string{"In progress", "Blocked", "Done"}

// ProjectStatuses are the selectable states for a project.
var ProjectStatuses = []string{"Active", "On hold", "Done"}

// TagsString joins tags into the comma-separated form used for storage/display.
func TagsString(tags []string) string {
	return strings.Join(tags, ", ")
}

// ParseTags splits a comma-separated string into trimmed, non-empty tags.
func ParseTags(s string) []string {
	var out []string
	for _, t := range strings.Split(s, ",") {
		if t = strings.TrimSpace(t); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// Hours returns the entry duration in decimal hours.
func (e TimeEntry) Hours() float64 {
	return float64(e.Minutes) / 60.0
}

// Amount returns the billable amount for this entry.
func (e TimeEntry) Amount() float64 {
	return e.Hours() * e.Rate
}

// Data is the full persisted document.
type Data struct {
	Clients  []Client    `json:"clients"`
	Projects []Project   `json:"projects"`
	Entries  []TimeEntry `json:"entries"`
}

// ClientByID returns a pointer to the matching client, or nil.
func (d *Data) ClientByID(id string) *Client {
	for i := range d.Clients {
		if d.Clients[i].ID == id {
			return &d.Clients[i]
		}
	}
	return nil
}

// ProjectByID returns a pointer to the matching project, or nil.
func (d *Data) ProjectByID(id string) *Project {
	for i := range d.Projects {
		if d.Projects[i].ID == id {
			return &d.Projects[i]
		}
	}
	return nil
}

// ProjectsForClient returns the projects belonging to the given client.
func (d *Data) ProjectsForClient(clientID string) []Project {
	var out []Project
	for _, p := range d.Projects {
		if p.ClientID == clientID {
			out = append(out, p)
		}
	}
	return out
}

// currencySymbols maps common ISO currency codes to their display symbols.
var currencySymbols = map[string]string{
	"USD": "$", "EUR": "€", "GBP": "£", "JPY": "¥", "CNY": "¥",
	"AUD": "A$", "CAD": "C$", "CHF": "CHF ", "INR": "₹", "IDR": "Rp",
	"SGD": "S$", "HKD": "HK$", "NZD": "NZ$", "SEK": "kr ", "NOK": "kr ",
	"DKK": "kr ", "BRL": "R$", "ZAR": "R", "KRW": "₩", "RUB": "₽",
	"MXN": "MX$", "AED": "AED ", "PLN": "zł ",
}

// CurrencySymbol returns a display symbol for a currency code, falling back to
// the code itself (with a trailing space) when unknown.
func CurrencySymbol(currency string) string {
	if currency == "" {
		currency = "USD"
	}
	if s, ok := currencySymbols[strings.ToUpper(currency)]; ok {
		return s
	}
	return currency + " "
}

// FormatMoney renders an amount with the currency's symbol and grouped
// thousands, e.g. "$1,250.00" or "€980.50".
func FormatMoney(amount float64, currency string) string {
	return CurrencySymbol(currency) + groupThousands(amount)
}

// groupThousands formats a value to two decimals with comma thousands
// separators (e.g. 1234567.5 -> "1,234,567.50").
func groupThousands(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	s := fmt.Sprintf("%.2f", v)
	intPart, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, frac = s[:i], s[i:]
	}
	var b strings.Builder
	n := len(intPart)
	for i, c := range intPart {
		if i > 0 && (n-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(c)
	}
	out := b.String() + frac
	if neg {
		out = "-" + out
	}
	return out
}

// FormatDuration renders minutes as "Hh Mm" (e.g. "2h 05m"), or "0m" for zero.
func FormatDuration(minutes int) string {
	if minutes <= 0 {
		return "0m"
	}
	h := minutes / 60
	m := minutes % 60
	if h == 0 {
		return fmt.Sprintf("%dm", m)
	}
	if m == 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dh %02dm", h, m)
}

// FormatHours renders minutes as decimal hours with two places (e.g. "2.50").
func FormatHours(minutes int) string {
	return fmt.Sprintf("%.2f", float64(minutes)/60.0)
}
