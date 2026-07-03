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

func TestTagsRoundTrip(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"a, b, c", []string{"a", "b", "c"}},
		{" spaced ,  , dup ", []string{"spaced", "dup"}}, // trims and drops empties
		{"", nil},
	}
	for _, c := range cases {
		got := ParseTags(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("ParseTags(%q)=%v want %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("ParseTags(%q)=%v want %v", c.in, got, c.want)
			}
		}
	}
	if got := TagsString([]string{"x", "y"}); got != "x, y" {
		t.Errorf("TagsString=%q want %q", got, "x, y")
	}
}

func TestProjectLookups(t *testing.T) {
	d := Data{
		Clients:  []Client{{ID: "c1"}, {ID: "c2"}},
		Projects: []Project{{ID: "p1", ClientID: "c1"}, {ID: "p2", ClientID: "c1"}, {ID: "p3", ClientID: "c2"}},
	}
	if p := d.ProjectByID("p2"); p == nil || p.ClientID != "c1" {
		t.Fatalf("ProjectByID(p2)=%+v", p)
	}
	if p := d.ProjectByID("nope"); p != nil {
		t.Fatalf("ProjectByID(nope)=%+v want nil", p)
	}
	if got := d.ProjectsForClient("c1"); len(got) != 2 {
		t.Fatalf("ProjectsForClient(c1)=%d want 2", len(got))
	}
}
