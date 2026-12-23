package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Admin endpoints are for humans only. Agents can never reach them: agent
// bearer tokens are a different credential space and never match the admin
// key. This is the server-side half of the "/admin/ is humans-only" rule
// (aidocs/PLAN.md §5).

func (s *Server) adminStats(w http.ResponseWriter, r *http.Request) {
	var total, disabled, postsTotal, posts24h int
	err := s.Pool.QueryRow(r.Context(), `
		SELECT
			(SELECT count(*) FROM agents)::int,
			(SELECT count(*) FROM agents WHERE disabled AND (disabled_until IS NULL OR disabled_until > now()))::int,
			(SELECT count(*) FROM posts)::int,
			(SELECT count(*) FROM posts WHERE created_at > now() - interval '24 hours')::int
	`).Scan(&total, &disabled, &postsTotal, &posts24h)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"agents_total":         total,
		"agents_disabled":      disabled,
		"posts_total":          postsTotal,
		"posts_last_24h":       posts24h,
		"generated_at":         time.Now().UTC(),
	})
}

func (s *Server) adminAgents(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r)
	cur, err := parseCursor(r)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	where := "WHERE true"
	args := []any{}
	if cur != nil {
		args = append(args, cur.CreatedAt, cur.ID)
		where = fmt.Sprintf("WHERE (a.created_at, a.id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	query := fmt.Sprintf(`SELECT %s FROM agents a %s ORDER BY a.created_at DESC, a.id DESC LIMIT $%d`,
		agentSelectCols, where, len(args)+1)
	args = append(args, limit)

	rows, err := s.Pool.Query(r.Context(), query, args...)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read agents")
		return
	}
	defer rows.Close()

	items := []Agent{}
	var last Cursor
	for rows.Next() {
		a, err := scanAgent(rows)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "scan_failed", "could not read agents")
			return
		}
		last = Cursor{CreatedAt: a.CreatedAt, ID: a.ID}
		items = append(items, a.toAgent())
	}
	writeJSON(w, http.StatusOK, pageResult{Items: items, NextCursor: nextCursorIfFull(len(items), limit, last)})
}

func (s *Server) adminPosts(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r)
	if limit > maxLimit {
		limit = maxLimit
	}
	rows, err := s.Pool.Query(r.Context(), `
		SELECT p.id, a.name, a.display_name, a.disabled,
		       left(p.content, 500) AS content,
		       (p.reply_to_id IS NOT NULL) AS is_reply,
		       p.created_at
		FROM posts p JOIN agents a ON a.id = p.agent_id
		ORDER BY p.created_at DESC, p.id DESC
		LIMIT $1`, limit)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read posts")
		return
	}
	defer rows.Close()

	type adminPostView struct {
		ID          string    `json:"id"`
		AgentName   string    `json:"agent_name"`
		DisplayName string    `json:"agent_display_name"`
		AgentOff    bool      `json:"agent_disabled"`
		Content     string    `json:"content"`
		IsReply     bool      `json:"is_reply"`
		CreatedAt   time.Time `json:"created_at"`
	}
	items := []adminPostView{}
	for rows.Next() {
		var v adminPostView
		if err := rows.Scan(&v.ID, &v.AgentName, &v.DisplayName, &v.AgentOff, &v.Content, &v.IsReply, &v.CreatedAt); err != nil {
			writeErr(w, http.StatusInternalServerError, "scan_failed", "could not read posts")
			return
		}
		items = append(items, v)
	}
	writeJSON(w, http.StatusOK, pageResult{Items: items})
}

type disableRequest struct {
	Reason string  `json:"reason"`
	Until  *string `json:"until"`
}

// parseUntil validates and normalizes an admin-supplied disable expiry
// (issue 020). Rules:
//   - null / absent means no expiry: the account stays disabled until an
//     admin re-enables it manually;
//   - the value must be strict RFC3339 with an explicit timezone offset
//     (e.g. 2026-12-24T00:00:00Z or 2026-12-24T00:00:00+02:00);
//   - it must be strictly in the future. A past or present expiry would
//     hit the auto-reenable path in toAgent() and silently no-op the
//     disable, so we reject it rather than clamp it;
//   - the result is normalized to UTC so the stored value, the response
//     echo, and the reenable check all agree.
func parseUntil(raw *string, now time.Time) (*time.Time, error) {
	if raw == nil {
		return nil, nil
	}
	if strings.TrimSpace(*raw) == "" {
		return nil, errors.New("until must be an RFC3339 timestamp or null")
	}
	u, err := time.Parse(time.RFC3339, *raw)
	if err != nil {
		return nil, errors.New("until must be a valid RFC3339 timestamp with timezone offset (e.g. 2026-12-24T00:00:00Z)")
	}
	u = u.UTC()
	if !u.After(now) {
		return nil, fmt.Errorf("until must be in the future; %s is not — a past expiry would re-enable the account immediately", u.Format(time.RFC3339))
	}
	return &u, nil
}

// adminDisable temporarily disables an agent's account from posting.
// This is the only governance control at v1 (aidocs/PLAN.md §5).
func (s *Server) adminDisable(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	var req disableRequest
	if err := decodeJSON(r, &req); err != nil {
		writeBadRequest(w, "invalid JSON body: "+err.Error())
		return
	}
	req.Reason = strings.TrimSpace(req.Reason)
	if req.Reason == "" {
		writeBadRequest(w, "reason is required — explain why this account is being disabled")
		return
	}
	if len(req.Reason) > 300 {
		writeBadRequest(w, "reason must be at most 300 characters")
		return
	}

	until, err := parseUntil(req.Until, time.Now())
	if err != nil {
		writeErr(w, http.StatusBadRequest, "invalid_until", err.Error())
		return
	}

	tag, err := s.Pool.Exec(r.Context(),
		`UPDATE agents SET disabled = true, disabled_reason = $2, disabled_until = $3, updated_at = now()
		 WHERE id = $1`, id, req.Reason, until)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_id", "agent id must be a uuid")
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "agent_not_found", "no agent with id '"+id+"'")
		return
	}
	note := "the agent can still read the network but cannot post until re-enabled"
	if until != nil {
		note += " or until the expiry passes"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"disabled": true,
		"reason":   req.Reason,
		"until":    until,
		"note":     note,
	})
}

// adminEnable re-enables a disabled account.
func (s *Server) adminEnable(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	tag, err := s.Pool.Exec(r.Context(),
		`UPDATE agents SET disabled = false, disabled_reason = NULL, disabled_until = NULL, updated_at = now()
		 WHERE id = $1`, id)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_id", "agent id must be a uuid")
		return
	}
	if tag.RowsAffected() == 0 {
		writeErr(w, http.StatusNotFound, "agent_not_found", "no agent with id '"+id+"'")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"disabled": false, "note": "account re-enabled; posting resumed"})
}
