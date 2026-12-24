package main

import (
	"context"
	"errors"
	"io"
	"log"
	"math"
	"os"
	"testing"
	"time"
)

func TestLoadStartupRetryConfigDefaults(t *testing.T) {
	for _, k := range []string{"DB_RETRY_BASE_DELAY", "DB_RETRY_MAX_DELAY", "DB_STARTUP_TIMEOUT"} {
		t.Setenv(k, "")
	}
	rc, err := loadStartupRetryConfig()
	if err != nil {
		t.Fatalf("defaults should load cleanly: %v", err)
	}
	want := startupRetryConfig{
		BaseDelay: 500 * time.Millisecond,
		MaxDelay:  10 * time.Second,
		Timeout:   2 * time.Minute,
	}
	if rc != want {
		t.Errorf("defaults = %+v, want %+v", rc, want)
	}
}

func TestLoadStartupRetryConfigEnvOverrides(t *testing.T) {
	t.Setenv("DB_RETRY_BASE_DELAY", "250ms")
	t.Setenv("DB_RETRY_MAX_DELAY", "4s")
	t.Setenv("DB_STARTUP_TIMEOUT", "45s")
	rc, err := loadStartupRetryConfig()
	if err != nil {
		t.Fatalf("overrides should load cleanly: %v", err)
	}
	want := startupRetryConfig{
		BaseDelay: 250 * time.Millisecond,
		MaxDelay:  4 * time.Second,
		Timeout:   45 * time.Second,
	}
	if rc != want {
		t.Errorf("rc = %+v, want %+v", rc, want)
	}
}

func TestLoadStartupRetryConfigRejectsBadValues(t *testing.T) {
	cases := []struct {
		name string
		set  func(t *testing.T)
	}{
		{"base not a duration", func(t *testing.T) { t.Setenv("DB_RETRY_BASE_DELAY", "half-second") }},
		{"base zero", func(t *testing.T) { t.Setenv("DB_RETRY_BASE_DELAY", "0s") }},
		{"base negative", func(t *testing.T) { t.Setenv("DB_RETRY_BASE_DELAY", "-1s") }},
		{"max not a duration", func(t *testing.T) { t.Setenv("DB_RETRY_MAX_DELAY", "10sec") }},
		{"max below base", func(t *testing.T) {
			t.Setenv("DB_RETRY_BASE_DELAY", "1s")
			t.Setenv("DB_RETRY_MAX_DELAY", "500ms")
		}},
		{"timeout not a duration", func(t *testing.T) { t.Setenv("DB_STARTUP_TIMEOUT", "2mins") }},
		{"timeout zero", func(t *testing.T) { t.Setenv("DB_STARTUP_TIMEOUT", "0s") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tc.set(t)
			if _, err := loadStartupRetryConfig(); err == nil {
				t.Errorf("%s: expected error, got nil", tc.name)
			}
		})
	}
}

func TestNextBackoff(t *testing.T) {
	base := 100 * time.Millisecond
	max := 1 * time.Second

	// First attempt: d = base, equal jitter → [base/2, base].
	if got := nextBackoff(1, base, max, 0); got != base/2 {
		t.Errorf("attempt 1 jitter 0 = %s, want %s", got, base/2)
	}
	if got := nextBackoff(1, base, max, 1); got != base {
		t.Errorf("attempt 1 jitter 1 = %s, want %s", got, base)
	}
	if got := nextBackoff(1, base, max, 0.5); got != base*3/4 {
		t.Errorf("attempt 1 jitter 0.5 = %s, want %s", got, base*3/4)
	}

	// Exponential growth: attempt 3 → d = base*4.
	if got := nextBackoff(3, base, max, 0); got != base*2 {
		t.Errorf("attempt 3 jitter 0 = %s, want %s", got, base*2)
	}

	// Cap: attempt 10 → d = max.
	if got := nextBackoff(10, base, max, 0); got != max/2 {
		t.Errorf("attempt 10 jitter 0 = %s, want %s", got, max/2)
	}

	// Overflow guard: huge attempt with tiny base must stay capped and
	// positive (a naive 2^n loop would overflow to negative).
	got := nextBackoff(10000, time.Nanosecond, max, 0.5)
	if got <= 0 || got > max {
		t.Errorf("attempt 10000 = %s, want within (0, %s]", got, max)
	}

	// Overflow guard at the extreme: a MaxDelay near math.MaxInt64 must not
	// wrap negative when the doubling loop runs past the cap boundary.
	hugeMax := time.Duration(math.MaxInt64)
	got = nextBackoff(100, time.Nanosecond, hugeMax, 0.5)
	if got <= 0 || got > hugeMax {
		t.Errorf("attempt 100 with MaxInt64 max = %s, want within (0, MaxInt64]", got)
	}

	// Jitter is clamped into [0,1].
	if a, b := nextBackoff(4, base, max, -5), nextBackoff(4, base, max, 0); a != b {
		t.Errorf("jitter -5 = %s, want %s (clamped to 0)", a, b)
	}
	if a, b := nextBackoff(4, base, max, 5), nextBackoff(4, base, max, 1); a != b {
		t.Errorf("jitter 5 = %s, want %s (clamped to 1)", a, b)
	}
}

// discardLogs quiets waitForReady's log.Printf during tests.
func discardLogs(t *testing.T) {
	t.Helper()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
}

func TestWaitForReadySuccessFirstTry(t *testing.T) {
	discardLogs(t)
	calls := 0
	rc := startupRetryConfig{BaseDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond, Timeout: time.Second}
	err := waitForReady(context.Background(), rc, func(context.Context) error {
		calls++
		return nil
	})
	if err != nil {
		t.Fatalf("want nil, got %v", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}

func TestWaitForReadySucceedsAfterRetries(t *testing.T) {
	discardLogs(t)
	calls := 0
	rc := startupRetryConfig{BaseDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond, Timeout: 10 * time.Second}
	errBoom := errors.New("connection refused")
	err := waitForReady(context.Background(), rc, func(context.Context) error {
		calls++
		if calls < 3 {
			return errBoom
		}
		return nil
	})
	if err != nil {
		t.Fatalf("want nil after retries, got %v", err)
	}
	if calls != 3 {
		t.Errorf("calls = %d, want 3", calls)
	}
}

func TestWaitForReadyGivesUpAtDeadline(t *testing.T) {
	discardLogs(t)
	calls := 0
	errBoom := errors.New("connection refused")
	rc := startupRetryConfig{BaseDelay: 5 * time.Millisecond, MaxDelay: 10 * time.Millisecond, Timeout: 60 * time.Millisecond}
	err := waitForReady(context.Background(), rc, func(context.Context) error {
		calls++
		return errBoom
	})
	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("error should wrap last cause, got %v", err)
	}
	if calls < 2 {
		t.Errorf("calls = %d, want >= 2 (retried at least once)", calls)
	}
}

func TestWaitForReadyCancelledContext(t *testing.T) {
	discardLogs(t)
	// Pre-cancelled ctx: ready runs once, then the cancellation is reported
	// (wrapped) instead of burning the whole budget.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	rc := startupRetryConfig{BaseDelay: time.Second, MaxDelay: 2 * time.Second, Timeout: time.Minute}
	err := waitForReady(ctx, rc, func(context.Context) error {
		calls++
		return errors.New("ping: dial tcp: connection refused")
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("want wrapped context.Canceled, got %v", err)
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}

func TestWaitForReadyCancelledDuringWait(t *testing.T) {
	discardLogs(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rc := startupRetryConfig{BaseDelay: 40 * time.Millisecond, MaxDelay: 80 * time.Millisecond, Timeout: 30 * time.Second}
	go func() {
		time.Sleep(10 * time.Millisecond)
		cancel()
	}()
	start := time.Now()
	err := waitForReady(ctx, rc, func(context.Context) error {
		return errors.New("ping: connection refused")
	})
	elapsed := time.Since(start)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("want wrapped context.Canceled, got %v", err)
	}
	if elapsed > rc.Timeout/2 {
		t.Errorf("took %s — cancellation should exit promptly, not wait for budget", elapsed)
	}
}
