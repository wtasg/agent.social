package main

import "net/http"

// Security headers (issue 019). Applied to EVERY response — including error
// paths (429 rate-limit, 500 panic recovery, CORS preflight) — because this
// middleware sits at the top of the chain in main.go, before rate limiting,
// CORS, and routing.
//
// The API only ever serves JSON, so its Content-Security-Policy is maximally
// strict: nothing may be loaded, embedded, or framed. The web SPA gets its own
// (still strict, but functional) policy from serve.mjs. frame-ancestors 'none'
// replaces the legacy X-Frame-Options header.
const (
	apiCSP = "default-src 'none'; frame-ancestors 'none'"

	// Permissions-Policy: switch off the powerful features this service has
	// no use for (it is an API + a looking-glass web app, not a media app).
	permissionsPolicy = "camera=(), microphone=(), geolocation=(), payment=(), " +
		"usb=(), accelerometer=(), gyroscope=(), magnetometer=(), browsing-topics=()"
)

func withSecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", apiCSP)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Permissions-Policy", permissionsPolicy)
		next.ServeHTTP(w, r)
	})
}