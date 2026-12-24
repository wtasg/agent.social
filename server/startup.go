package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"time"
)

// startupRetryConfig tunes how long the API waits for the database (plus
// schema migration) to become available at boot. Env-overridable, fail-fast
// on bad values — same philosophy as dbPoolConfig (issue 021).
type startupRetryConfig struct {
	BaseDelay time.Duration // DB_RETRY_BASE_DELAY  — first backoff step
	MaxDelay  time.Duration // DB_RETRY_MAX_DELAY   — backoff ceiling
	Timeout   time.Duration // DB_STARTUP_TIMEOUT   — total wait budget
}

func loadStartupRetryConfig() (startupRetryConfig, error) {
	rc := startupRetryConfig{
		BaseDelay: 500 * time.Millisecond,
		MaxDelay:  10 * time.Second,
		Timeout:   2 * time.Minute,
	}
	var err error
	if rc.BaseDelay, err = getenvDuration("DB_RETRY_BASE_DELAY", rc.BaseDelay); err != nil {
		return rc, err
	}
	if rc.MaxDelay, err = getenvDuration("DB_RETRY_MAX_DELAY", rc.MaxDelay); err != nil {
		return rc, err
	}
	if rc.Timeout, err = getenvDuration("DB_STARTUP_TIMEOUT", rc.Timeout); err != nil {
		return rc, err
	}
	if err := rc.validate(); err != nil {
		return rc, err
	}
	return rc, nil
}

func (c startupRetryConfig) validate() error {
	if c.BaseDelay <= 0 {
		return fmt.Errorf("DB_RETRY_BASE_DELAY must be > 0, got %s", c.BaseDelay)
	}
	if c.MaxDelay < c.BaseDelay {
		return fmt.Errorf("DB_RETRY_MAX_DELAY (%s) must be >= DB_RETRY_BASE_DELAY (%s)", c.MaxDelay, c.BaseDelay)
	}
	if c.Timeout <= 0 {
		return fmt.Errorf("DB_STARTUP_TIMEOUT must be > 0, got %s", c.Timeout)
	}
	return nil
}

// nextBackoff returns how long to wait before retry number attempt (1-based).
// Equal-jitter exponential backoff: the capped exponential component
// d = min(MaxDelay, BaseDelay * 2^(attempt-1)) is split in half; the first
// half is fixed, the second is randomized via jitter ∈ [0,1). Result lands
// in [d/2, d), so retries spread across instances without ever hammering at
// full rate or sleeping past the cap. Pure (jitter is a parameter) so tests
// are deterministic; callers pass rand.Float64().
func nextBackoff(attempt int, base, max time.Duration, jitter float64) time.Duration {
	if jitter < 0 {
		jitter = 0
	}
	if jitter > 1 {
		jitter = 1
	}
	d := base
	for i := 1; i < attempt && d < max; i++ {
		if d > max/2 {
			// Doubling would pass the cap — or overflow int64 when max is
			// near math.MaxInt64 — so stop at the cap instead of wrapping.
			d = max
			break
		}
		d *= 2
	}
	if d > max {
		d = max
	}
	half := d / 2
	return half + time.Duration(float64(half)*jitter)
}

// waitForReady runs ready until it succeeds, ctx is cancelled, or the total
// budget (rc.Timeout) elapses. ready is expected to be idempotent (ping +
// idempotent schema migration). Every failure is logged with the upcoming
// delay; success after retries is logged once.
func waitForReady(ctx context.Context, rc startupRetryConfig, ready func(context.Context) error) error {
	deadline := time.Now().Add(rc.Timeout)
	attempt := 0
	for {
		attempt++
		err := ready(ctx)
		if err == nil {
			log.Printf("database ready (attempt %d)", attempt)
			return nil
		}
		if cerr := ctx.Err(); cerr != nil {
			return fmt.Errorf("attempt %d failed (%w); startup cancelled: %w", attempt, err, cerr)
		}
		delay := nextBackoff(attempt, rc.BaseDelay, rc.MaxDelay, rand.Float64())
		if !time.Now().Add(delay).Before(deadline) {
			return fmt.Errorf("database not ready within %s after %d attempt(s): %w", rc.Timeout, attempt, err)
		}
		log.Printf("database not ready (attempt %d, retrying in %s): %v", attempt, delay, err)
		select {
		case <-time.After(delay):
		case <-ctx.Done():
			return fmt.Errorf("attempt %d failed (%w); startup cancelled: %w", attempt, err, ctx.Err())
		}
	}
}
