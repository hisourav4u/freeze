package main

import (
	"fmt"
	"strings"
	"time"
)

// Policy is a change-freeze calendar. Flat key: value lines, repeatable keys —
// no YAML dependency, and it reads like a policy document.
type Policy struct {
	Timezone string
	Weekends bool
	Holidays []string    // YYYY-MM-DD
	Windows  [][2]string // {start, end} inclusive, YYYY-MM-DD
}

// ParsePolicy reads the freeze calendar.
func ParsePolicy(b []byte) (Policy, error) {
	var p Policy
	for i, raw := range strings.Split(string(b), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.Index(line, " #"); i >= 0 { // strip trailing inline comment
			line = strings.TrimSpace(line[:i])
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			return p, fmt.Errorf("line %d: expected `key: value`, got %q", i+1, line)
		}
		key := strings.TrimSpace(k)
		val := strings.TrimSpace(v)
		switch key {
		case "timezone":
			p.Timezone = val
		case "weekends":
			p.Weekends = val == "true" || val == "yes"
		case "holiday":
			if !isDate(val) {
				return p, fmt.Errorf("line %d: holiday must be YYYY-MM-DD, got %q", i+1, val)
			}
			p.Holidays = append(p.Holidays, val)
		case "window":
			s, e, ok := strings.Cut(val, "..")
			s, e = strings.TrimSpace(s), strings.TrimSpace(e)
			if !ok || !isDate(s) || !isDate(e) {
				return p, fmt.Errorf("line %d: window must be YYYY-MM-DD..YYYY-MM-DD, got %q", i+1, val)
			}
			p.Windows = append(p.Windows, [2]string{s, e})
		default:
			return p, fmt.Errorf("line %d: unknown key %q", i+1, key)
		}
	}
	return p, nil
}

func isDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// Decision reports whether deploys are frozen at time `now`, and why. An active
// incident always freezes, regardless of the calendar.
func (p Policy) Decision(now time.Time, activeIncident bool) (frozen bool, reason string) {
	if activeIncident {
		return true, "active incident — deploys frozen"
	}
	loc := time.UTC
	if p.Timezone != "" {
		if l, err := time.LoadLocation(p.Timezone); err == nil {
			loc = l
		}
	}
	t := now.In(loc)
	date := t.Format("2006-01-02")

	if p.Weekends && (t.Weekday() == time.Saturday || t.Weekday() == time.Sunday) {
		return true, fmt.Sprintf("weekend freeze (%s)", t.Weekday())
	}
	for _, h := range p.Holidays {
		if h == date {
			return true, fmt.Sprintf("holiday freeze (%s)", h)
		}
	}
	for _, w := range p.Windows {
		if date >= w[0] && date <= w[1] { // ISO dates compare chronologically
			return true, fmt.Sprintf("freeze window %s..%s", w[0], w[1])
		}
	}
	return false, "no freeze in effect"
}
