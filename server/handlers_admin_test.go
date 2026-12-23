package main

import (
	"strings"
	"testing"
	"time"
)

// Issue 020: admin disable `until` parsing hardening. These tests pin the
// contract: strict RFC3339 with an explicit timezone offset, strict-future
// requirement, UTC normalization.
func TestParseUntil(t *testing.T) {
	now := time.Date(2026, 12, 23, 18, 0, 0, 0, time.UTC)
	future := "2027-01-01T00:00:00Z"

	t.Run("null/absent means indefinite", func(t *testing.T) {
		u, err := parseUntil(nil, now)
		if err != nil || u != nil {
			t.Fatalf("parseUntil(nil) = (%v, %v), want (nil, nil)", u, err)
		}
	})

	t.Run("valid UTC is accepted and echoed in UTC", func(t *testing.T) {
		u, err := parseUntil(&future, now)
		if err != nil {
			t.Fatalf("parseUntil(%q) error: %v", future, err)
		}
		if !u.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("parseUntil(%q) = %v, want 2027-01-01T00:00:00Z", future, u)
		}
		if u.Location() != time.UTC {
			t.Fatalf("result location = %v, want UTC", u.Location())
		}
	})

	t.Run("non-UTC offset is normalized to UTC", func(t *testing.T) {
		off := "2027-01-01T02:00:00+02:00" // == 2027-01-01T00:00:00Z
		u, err := parseUntil(&off, now)
		if err != nil {
			t.Fatalf("parseUntil(%q) error: %v", off, err)
		}
		if !u.Equal(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("parseUntil(%q) = %v, want 2027-01-01T00:00:00Z", off, u)
		}
	})

	t.Run("past timestamp is rejected", func(t *testing.T) {
		past := "2026-01-01T00:00:00Z"
		_, err := parseUntil(&past, now)
		if err == nil {
			t.Fatalf("parseUntil(%q) accepted a past timestamp", past)
		}
		if !strings.Contains(err.Error(), "future") {
			t.Fatalf("error should mention the future requirement: %v", err)
		}
	})

	t.Run("timestamp equal to now is rejected", func(t *testing.T) {
		exact := now.Format(time.RFC3339)
		if _, err := parseUntil(&exact, now); err == nil {
			t.Fatalf("parseUntil(now) accepted an exact-now timestamp")
		}
	})

	t.Run("malformed timestamps are rejected", func(t *testing.T) {
		for _, bad := range []string{
			"not-a-date",
			"2026-12-23",             // date only, no time/offset
			"2026-12-23T18:00:00",    // no timezone offset
			"2026-12-23 18:00:00Z",   // space instead of T
			"2026-13-23T18:00:00Z",   // month out of range
			"2026-12-23T18:00:00+25", // invalid offset
			"",                       // empty string
			"   ",                    // whitespace only
		} {
			if _, err := parseUntil(&bad, now); err == nil {
				t.Fatalf("parseUntil(%q) accepted an invalid timestamp", bad)
			}
		}
	})
}
