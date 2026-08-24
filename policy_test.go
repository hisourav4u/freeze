package main

import (
	"testing"
	"time"
)

const sample = `
timezone: UTC
weekends: true
holiday: 2026-12-25
holiday: 2026-01-01
window: 2026-11-27..2026-11-30
`

func mustParse(t *testing.T) Policy {
	t.Helper()
	p, err := ParsePolicy([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func at(s string) time.Time {
	tm, _ := time.Parse(time.RFC3339, s)
	return tm
}

func TestParsePolicy(t *testing.T) {
	p := mustParse(t)
	if !p.Weekends || p.Timezone != "UTC" {
		t.Errorf("policy = %+v", p)
	}
	if len(p.Holidays) != 2 || len(p.Windows) != 1 {
		t.Errorf("holidays=%d windows=%d", len(p.Holidays), len(p.Windows))
	}
}

func TestDecision(t *testing.T) {
	p := mustParse(t)
	cases := []struct {
		name       string
		when       string
		incident   bool
		wantFrozen bool
	}{
		{"ordinary weekday", "2026-08-26T12:00:00Z", false, false}, // Wednesday
		{"saturday", "2026-08-22T12:00:00Z", false, true},          // Saturday
		{"sunday", "2026-08-23T12:00:00Z", false, true},            // Sunday
		{"christmas", "2026-12-25T09:00:00Z", false, true},         // holiday (a Friday anyway)
		{"in window", "2026-11-30T10:00:00Z", false, true},         // Monday, inside window
		{"day after window", "2026-12-01T10:00:00Z", false, false}, // Tuesday, window ended
		{"incident overrides", "2026-08-26T12:00:00Z", true, true}, // weekday but incident
	}
	for _, c := range cases {
		frozen, reason := p.Decision(at(c.when), c.incident)
		if frozen != c.wantFrozen {
			t.Errorf("%s (%s): frozen=%v (%s), want %v", c.name, c.when, frozen, reason, c.wantFrozen)
		}
	}
}

func TestTimezoneShiftsDay(t *testing.T) {
	// 2026-12-25 01:00 in Kolkata (UTC+5:30) is still 2026-12-24 19:30 UTC.
	// With an IST policy, the Kolkata calendar day (the 25th) must drive the freeze.
	p, err := ParsePolicy([]byte("timezone: Asia/Kolkata\nholiday: 2026-12-25\n"))
	if err != nil {
		t.Fatal(err)
	}
	frozen, _ := p.Decision(at("2026-12-24T19:30:00Z"), false)
	if !frozen {
		t.Error("expected freeze: it is already the 25th in Asia/Kolkata")
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := ParsePolicy([]byte("holiday: not-a-date\n")); err == nil {
		t.Error("expected error for bad holiday")
	}
	if _, err := ParsePolicy([]byte("window: 2026-01-01\n")); err == nil {
		t.Error("expected error for malformed window")
	}
}
