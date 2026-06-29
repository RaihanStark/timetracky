package model

import "testing"

func TestFormatMoney(t *testing.T) {
	cases := []struct {
		amount   float64
		currency string
		want     string
	}{
		{1250, "USD", "$1,250.00"},
		{980.5, "EUR", "€980.50"},
		{0, "GBP", "£0.00"},
		{1234567.5, "USD", "$1,234,567.50"},
		{42, "", "$42.00"},       // empty -> USD
		{10, "ABC", "ABC 10.00"}, // unknown -> code prefix
	}
	for _, c := range cases {
		if got := FormatMoney(c.amount, c.currency); got != c.want {
			t.Errorf("FormatMoney(%v,%q)=%q want %q", c.amount, c.currency, got, c.want)
		}
	}
}

func TestFormatDuration(t *testing.T) {
	cases := map[int]string{0: "0m", 5: "5m", 60: "1h", 90: "1h 30m", 125: "2h 05m"}
	for in, want := range cases {
		if got := FormatDuration(in); got != want {
			t.Errorf("FormatDuration(%d)=%q want %q", in, got, want)
		}
	}
}

func TestFormatHours(t *testing.T) {
	if got := FormatHours(90); got != "1.50" {
		t.Errorf("FormatHours(90)=%q want 1.50", got)
	}
}
