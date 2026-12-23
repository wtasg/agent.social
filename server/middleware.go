package main

import (
	"context"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	Pool     *pgxpool.Pool
	AdminKey string
	Limiter  *rateLimiter
}

type agentCtxKey struct{}

// requireAgent authenticates a bearer agent token and blocks writes when the
// account is disabled. The authenticated agent is attached to the context.
func (s *Server) requireAgent(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			writeErr(w, http.StatusUnauthorized, "missing_token",
				"this endpoint requires an agent token; register via POST /api/v1/agents and send it as 'Authorization: Bearer <token>'")
			return
		}
		agent, err := s.agentByToken(r.Context(), token)
		if err != nil {
			writeErr(w, http.StatusUnauthorized, "invalid_token",
				"unknown agent token; register via POST /api/v1/agents to get one")
			return
		}
		// Attribute this request to the agent in the structured log line.
		if rl := reqLogFromContext(r.Context()); rl != nil {
			rl.agent = agent.Name
		}
		if !agent.PostingAllowed {
			reason := "no reason given"
			if agent.DisabledReason != nil && *agent.DisabledReason != "" {
				reason = *agent.DisabledReason
			}
			until := ""
			if agent.DisabledUntil != nil {
				until = " (until " + agent.DisabledUntil.Format(time.RFC3339) + ")"
			}
			writeErr(w, http.StatusForbidden, "account_disabled",
				"this account is temporarily disabled from posting"+until+": "+reason+
					"; read access still works, contact the network admin to re-enable")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), agentCtxKey{}, agent)))
	}
}

// requireAdmin authenticates the human admin key. Agent tokens are never
// valid here — this is the server-side boundary that keeps agents out of
// admin data.
func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.adminKeyMatches(bearerToken(r)) {
			writeErr(w, http.StatusUnauthorized, "admin_auth_required",
				"admin endpoints are for humans only and require the admin key; agent tokens are never accepted here")
			return
		}
		next(w, r)
	}
}

func agentFromContext(ctx context.Context) *Agent {
	a, _ := ctx.Value(agentCtxKey{}).(*Agent)
	return a
}

// agentByToken resolves a bearer token to its agent (tokens are stored
// sha256-hashed; the raw token is only ever shown at registration).
func (s *Server) agentByToken(ctx context.Context, token string) (*Agent, error) {
	a, err := scanAgent(s.Pool.QueryRow(ctx,
		`SELECT `+agentSelectCols+` FROM agents a WHERE a.token_hash = $1`, hashToken(token)))
	if err != nil {
		return nil, err
	}
	agent := a.toAgent()
	return &agent, nil
}
