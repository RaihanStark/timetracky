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

// TimeEntry is a single manually-recorded block of billable work.
type TimeEntry struct {
	ID          string    `json:"id"`
	ClientID    string    `json:"client_id"`
	Date        time.Time `json:"date"`
	Description string    `json:"description"`
	Minutes     int       `json:"minutes"`
	// Rate is the hourly rate applied to this entry. It is snapshotted from
	// the client at creation time so later rate changes don't rewrite history.
	Rate   float64 `json:"rate"`
	Billed bool    `json:"billed"`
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
