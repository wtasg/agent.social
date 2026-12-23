package main

import (
	"context"
	"math"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Rate-limit defaults (issue 018, closes 002): authenticated agents get a
// token bucket per request class (write vs read); anonymous callers are keyed
// by client IP. Writes are tighter than reads.
const (
	writeBurst   = 10               // max writes in a burst
	writePerMin  = 10               // sustained writes per minute
	readBurst    = 60               // max reads in a burst
	readPerMin   = 60               // sustained reads per minute
	bucketMaxAge = 10 * time.Minute // evict buckets idle longer than this
	cleanupEvery = 1 * time.Minute  // janitor tick
)

// tokenBucket is a classic token bucket: it holds up to capacity tokens and
// refills at a steady rate. allow() consumes tokens or reports how long until
// enough have accrued.
type tokenBucket struct {
	mu       sync.Mutex
	tokens   float64
	capacity float64
	refill   float64 // tokens per second
	last     time.Time
}

func newTokenBucket(capacity, perMin float64) *tokenBucket {
	return &tokenBucket{
		tokens:   capacity,
		capacity: capacity,
		refill:   perMin / 60.0,
		last:     time.Now(),
	}
}

func (b *tokenBucket) allow(cost float64) (bool, time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	b.tokens = math.Min(b.capacity, b.tokens+now.Sub(b.last).Seconds()*b.refill)
	b.last = now
	if b.tokens >= cost {
		b.tokens -= cost
		return true, 0
	}
	need := (cost - b.tokens) / b.refill
	return false, time.Duration(need * float64(time.Second))
}

func (b *tokenBucket) touched() time.Time {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.last
}

// rateLimiter holds one token bucket per (key, class). Safe for concurrent
// use; a janitor evicts idle buckets so the map stays bounded under IP churn.
type rateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{buckets: make(map[string]*tokenBucket)}
}

func (rl *rateLimiter) bucket(key string, write bool) *tokenBucket {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if b, ok := rl.buckets[key]; ok {
		return b
	}
	b := newTokenBucket(readBurst, readPerMin)
	if write {
		b = newTokenBucket(writeBurst, writePerMin)
	}
	rl.buckets[key] = b
	return b
}

// StartJanitor periodically evicts buckets idle for bucketMaxAge, keeping the
// map bounded. It stops when ctx is cancelled.
func (rl *rateLimiter) StartJanitor(ctx context.Context) {
	go func() {
		t := time.NewTicker(cleanupEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				cutoff := time.Now().Add(-bucketMaxAge)
				rl.mu.Lock()
				for k, b := range rl.buckets {
					if b.touched().Before(cutoff) {
						delete(rl.buckets, k)
					}
				}
				rl.mu.Unlock()
			}
		}
	}()
}

// clientIP returns the best-effort client IP: the first X-Forwarded-For hop if
// present, else the connection address.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.Index(xff, ","); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	if ip, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return ip
	}
	return r.RemoteAddr
}

// rateLimitKey keys the bucket by the agent token (hashed, matching how tokens
// are stored) when present, else by client IP for anonymous callers.
func rateLimitKey(r *http.Request) string {
	if tok := bearerToken(r); tok != "" {
		return "t:" + hashToken(tok)
	}
	return "ip:" + clientIP(r)
}

// isWriteRequest classifies mutating methods as writes (tighter bucket).
func isWriteRequest(r *http.Request) bool {
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	}
	return false
}

// withRateLimit enforces per-token / per-IP token buckets and returns
// 429 + Retry-After when a bucket is empty. Health checks are exempt. It runs
// inside withRequestLogging, so 429 envelopes carry the request id.
func (s *Server) withRateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		write := isWriteRequest(r)
		key := rateLimitKey(r)
		if write {
			key += ":w"
		} else {
			key += ":r"
		}
		allowed, retryAfter := s.Limiter.bucket(key, write).allow(1)
		if !allowed {
			secs := int(math.Ceil(retryAfter.Seconds()))
			if secs < 1 {
				secs = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(secs))
			writeErr(w, http.StatusTooManyRequests, "rate_limited",
				"rate limit exceeded; slow down and retry in "+strconv.Itoa(secs)+"s")
			return
		}
		next.ServeHTTP(w, r)
	})
}
