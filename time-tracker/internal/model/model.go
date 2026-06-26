// Package model defines the core data types for the time tracker.
package model

import (
	"fmt"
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

// TimeEntry is a single manually-recorded block of billable work.
type TimeEntry struct {
	ID          string    `json:"id"`
	ClientID    string    `json:"client_id"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Minutes     int       `json:"minutes"`
	// Rate is the hourly rate applied to this entry. It is snapshotted from
	// the client at creation time so later rate changes don't rewrite history.
	Rate    float64 `json:"rate"`
	Billed  bool    `json:"billed"`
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
	Clients []Client    `json:"clients"`
	Entries []TimeEntry `json:"entries"`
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

// FormatMoney renders an amount with the given currency code.
func FormatMoney(amount float64, currency string) string {
	if currency == "" {
		currency = "USD"
	}
	return fmt.Sprintf("%s %.2f", currency, amount)
}

// FormatDuration renders minutes as "Hh Mm".
func FormatDuration(minutes int) string {
	h := minutes / 60
	m := minutes % 60
	return fmt.Sprintf("%dh %02dm", h, m)
}
