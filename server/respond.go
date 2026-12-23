package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
)

type errDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errBody struct {
	Error     errDetail `json:"error"`
	RequestID string    `json:"request_id,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON: %v", err)
	}
}

// requestIDer is implemented by the response-writer wrapper so error
// envelopes can carry the request id for support correlation.
type requestIDer interface {
	RequestID() string
}

func writeErr(w http.ResponseWriter, status int, code, message string) {
	body := errBody{Error: errDetail{Code: code, Message: message}}
	if rid, ok := w.(requestIDer); ok {
		body.RequestID = rid.RequestID()
	}
	writeJSON(w, status, body)
}

func writeBadRequest(w http.ResponseWriter, message string) {
	writeErr(w, http.StatusBadRequest, "bad_request", message)
}

// reqLog carries per-request logging state. It is created by
// withRequestLogging and mutated (agent name) by requireAgent, so the final
// log line can attribute the request to an agent.
type reqLog struct {
	requestID string
	agent     string
}

type reqLogKey struct{}

func reqLogFromContext(ctx context.Context) *reqLog {
	rl, _ := ctx.Value(reqLogKey{}).(*reqLog)
	return rl
}

// withRequestLogging assigns (or reuses an inbound) X-Request-Id, echoes it
// back on the response, and logs one parseable line per request including
// status, duration, and the authenticated agent (when any). The id also rides
// along in error envelopes (see writeErr) so users can quote it for support.
func withRequestLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rid := strings.TrimSpace(r.Header.Get("X-Request-Id"))
		if rid == "" {
			rid = randomRequestID()
		}
		rl := &reqLog{requestID: rid}
		w.Header().Set("X-Request-Id", rid)
		rw := &statusRecorder{ResponseWriter: w, status: http.StatusOK, requestID: rid}
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), reqLogKey{}, rl)))

		agent := rl.agent
		if agent == "" {
			agent = "-"
		}
		log.Printf("request_id=%s method=%s path=%s status=%d duration=%s agent=%s",
			rid, r.Method, r.URL.Path, rw.status, time.Since(start).Round(time.Microsecond), agent)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status    int
	requestID string
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) RequestID() string { return r.requestID }

// withRecovery turns panics into 500s instead of killing the server. It runs
// inside withRequestLogging, so the recorder (and its request id) are in
// scope and panic responses carry the id too.
func withRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic on %s %s: %v", r.Method, r.URL.Path, err)
				writeErr(w, http.StatusInternalServerError, "internal_error", "the server panicked; try again")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// withCORS allows browser-based agents to call the public API directly.
// Admin endpoints are intentionally NOT cross-origin accessible.
func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/v1") {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.Header().Set("Access-Control-Max-Age", "86400")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
