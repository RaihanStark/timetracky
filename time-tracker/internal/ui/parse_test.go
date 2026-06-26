package ui

import "testing"

func TestParseDuration(t *testing.T) {
	cases := map[string]int{
		"1.5": 90, "90m": 90, "2h": 120, "1h30m": 90, "0.25": 15, "  2h 0m ": 120,
	}
	for in, want := range cases {
		got, err := parseDuration(in)
		if err != nil || got != want {
			t.Errorf("parseDuration(%q)=%d,%v want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "abc", "-1", "0", "1x"} {
		if _, err := parseDuration(bad); err == nil {
			t.Errorf("parseDuration(%q) expected error", bad)
		}
	}
}
