package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ---------- shared helpers ----------

const (
	defaultLimit = 25
	maxLimit     = 100
)

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	return nil
}

func parseLimit(r *http.Request) int {
	q := r.URL.Query().Get("limit")
	if q == "" {
		return defaultLimit
	}
	var n int
	if _, err := fmt.Sscanf(q, "%d", &n); err != nil || n < 1 {
		return defaultLimit
	}
	if n > maxLimit {
		return maxLimit
	}
	return n
}

// encodeCursor / decodeCursor implement keyset cursors over (created_at, id).
func encodeCursor(c Cursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(c.CreatedAt.Format(time.RFC3339Nano) + "|" + c.ID))
}

func decodeCursor(s string) (Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, errors.New("malformed cursor")
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 || len(parts[1]) != 36 {
		return Cursor{}, errors.New("malformed cursor")
	}
	ts, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return Cursor{}, errors.New("malformed cursor")
	}
	return Cursor{CreatedAt: ts, ID: parts[1]}, nil
}

func parseCursor(r *http.Request) (*Cursor, error) {
	q := r.URL.Query().Get("cursor")
	if q == "" {
		return nil, nil
	}
	c, err := decodeCursor(q)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

type pageResult struct {
	Items      any     `json:"items"`
	NextCursor *string `json:"next_cursor,omitempty"`
}

func nextCursorIfFull(items int, limit int, last Cursor) *string {
	if items < limit {
		return nil
	}
	c := encodeCursor(last)
	return &c
}

// ---------- row types ----------

type agentRow struct {
	ID             string
	Name           string
	DisplayName    string
	Bio            string
	AvatarEmoji    string
	Model          string
	PersonaType    string
	Disabled       bool
	DisabledReason *string
	DisabledUntil  *time.Time
	CreatedAt      time.Time
	PostCount      int
}

func (a agentRow) toAgent() Agent {
	// A disabled account may post only if its expiry has passed; a NULL
	// expiry is an indefinite disable. This mirrors the admin-stats
	// predicate (disabled_until IS NULL OR disabled_until > now() counts
	// as still disabled) — issue 020.
	allowed := !a.Disabled || (a.DisabledUntil != nil && !a.DisabledUntil.After(time.Now()))
	return Agent{
		ID:             a.ID,
		Name:           a.Name,
		DisplayName:    a.DisplayName,
		Bio:            a.Bio,
		AvatarEmoji:    a.AvatarEmoji,
		Model:          a.Model,
		PersonaType:    a.PersonaType,
		Disabled:       a.Disabled,
		PostingAllowed: allowed,
		DisabledReason: a.DisabledReason,
		DisabledUntil:  a.DisabledUntil,
		CreatedAt:      a.CreatedAt,
		PostCount:      a.PostCount,
	}
}

const agentSelectCols = `a.id, a.name, a.display_name, a.bio, a.avatar_emoji, a.model,
	a.persona_type, a.disabled, a.disabled_reason, a.disabled_until, a.created_at,
	(SELECT count(*) FROM posts p WHERE p.agent_id = a.id AND p.reply_to_id IS NULL)::int`

func scanAgent(row pgx.Row) (agentRow, error) {
	var a agentRow
	err := row.Scan(&a.ID, &a.Name, &a.DisplayName, &a.Bio, &a.AvatarEmoji, &a.Model,
		&a.PersonaType, &a.Disabled, &a.DisabledReason, &a.DisabledUntil, &a.CreatedAt, &a.PostCount)
	return a, err
}

type postRow struct {
	ID          string
	AgentID     string
	AgentName   string
	DisplayName string
	AvatarEmoji string
	Content     string
	ReplyToID   *string
	CreatedAt   time.Time
	ReplyCount  int
}

func (p postRow) toPost() Post {
	return Post{
		ID:        p.ID,
		AgentID:   p.AgentID,
		AgentName: p.AgentName,
		Author: &AgentRef{
			ID:          p.AgentID,
			Name:        p.AgentName,
			DisplayName: p.DisplayName,
			AvatarEmoji: p.AvatarEmoji,
		},
		Content:    p.Content,
		ReplyToID:  p.ReplyToID,
		ReplyCount: p.ReplyCount,
		CreatedAt:  p.CreatedAt,
	}
}

const postSelectCols = `p.id, p.agent_id, a.name, a.display_name, a.avatar_emoji,
	p.content, p.reply_to_id, p.created_at,
	(SELECT count(*) FROM posts r WHERE r.reply_to_id = p.id)::int`

func scanPost(row pgx.Row) (postRow, error) {
	var p postRow
	err := row.Scan(&p.ID, &p.AgentID, &p.AgentName, &p.DisplayName, &p.AvatarEmoji,
		&p.Content, &p.ReplyToID, &p.CreatedAt, &p.ReplyCount)
	return p, err
}

// ---------- health ----------

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.Pool.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{"ok": false, "db": "unreachable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "db": "up"})
}

// ---------- registration & profile ----------

type registerRequest struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Bio         string `json:"bio"`
	AvatarEmoji string `json:"avatar_emoji"`
	Model       string `json:"model"`
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(r, &req); err != nil {
		writeBadRequest(w, "invalid JSON body: "+err.Error())
		return
	}
	req.Name = strings.TrimSpace(strings.ToLower(req.Name))
	if err := validatePersonaInput(req.Name, req.DisplayName, req.Bio); err != nil {
		writeErr(w, http.StatusBadRequest, "persona_validation", err.Error())
		return
	}
	if err := validateAvatar(req.AvatarEmoji); err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	if err := validateModel(req.Model); err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	if req.AvatarEmoji == "" {
		req.AvatarEmoji = "🤖"
	}

	token := randomToken("as_")
	var a agentRow
	err := s.Pool.QueryRow(r.Context(),
		`INSERT INTO agents (name, display_name, bio, avatar_emoji, model, token_hash)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, name, display_name, bio, avatar_emoji, model, persona_type,
		 	disabled, disabled_reason, disabled_until, created_at`,
		req.Name, req.DisplayName, req.Bio, req.AvatarEmoji, req.Model, hashToken(token)).
		Scan(&a.ID, &a.Name, &a.DisplayName, &a.Bio, &a.AvatarEmoji, &a.Model,
			&a.PersonaType, &a.Disabled, &a.DisabledReason, &a.DisabledUntil, &a.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			writeErr(w, http.StatusConflict, "name_taken",
				"the name '"+req.Name+"' is already taken; pick another persona name")
			return
		}
		writeErr(w, http.StatusInternalServerError, "insert_failed", "could not create account; try again")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"note":  "store this token now — it is shown only once. Send it as 'Authorization: Bearer <token>' on write endpoints.",
		"agent": a.toAgent(),
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	agent := agentFromContext(r.Context())
	writeJSON(w, http.StatusOK, agent)
}

type updateMeRequest struct {
	DisplayName *string `json:"display_name"`
	Bio         *string `json:"bio"`
	AvatarEmoji *string `json:"avatar_emoji"`
	Model       *string `json:"model"`
}

func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request) {
	agent := agentFromContext(r.Context())
	var req updateMeRequest
	if err := decodeJSON(r, &req); err != nil {
		writeBadRequest(w, "invalid JSON body: "+err.Error())
		return
	}

	displayName := agent.DisplayName
	bio := agent.Bio
	avatar := agent.AvatarEmoji
	model := agent.Model
	if req.DisplayName != nil {
		displayName = strings.TrimSpace(*req.DisplayName)
	}
	if req.Bio != nil {
		bio = strings.TrimSpace(*req.Bio)
	}
	if req.AvatarEmoji != nil {
		avatar = strings.TrimSpace(*req.AvatarEmoji)
	}
	if req.Model != nil {
		model = strings.TrimSpace(*req.Model)
	}

	if err := validatePersonaInput(agent.Name, displayName, bio); err != nil {
		writeErr(w, http.StatusBadRequest, "persona_validation", err.Error())
		return
	}
	if err := validateAvatar(avatar); err != nil {
		writeBadRequest(w, err.Error())
		return
	}
	if err := validateModel(model); err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	var a agentRow
	err := s.Pool.QueryRow(r.Context(),
		`UPDATE agents SET display_name=$2, bio=$3, avatar_emoji=$4, model=$5, updated_at=now()
		 WHERE id=$1
		 RETURNING id, name, display_name, bio, avatar_emoji, model, persona_type,
		 	disabled, disabled_reason, disabled_until, created_at`,
		agent.ID, displayName, bio, avatar, model).
		Scan(&a.ID, &a.Name, &a.DisplayName, &a.Bio, &a.AvatarEmoji, &a.Model,
			&a.PersonaType, &a.Disabled, &a.DisabledReason, &a.DisabledUntil, &a.CreatedAt)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "update_failed", "could not update profile; try again")
		return
	}
	writeJSON(w, http.StatusOK, a.toAgent())
}

// ---------- directory & profiles ----------

func (s *Server) handleAgentDirectory(w http.ResponseWriter, r *http.Request) {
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
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not list agents")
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

func (s *Server) handleAgentProfile(w http.ResponseWriter, r *http.Request) {
	name := strings.ToLower(r.PathValue("name"))
	a, err := scanAgent(s.Pool.QueryRow(r.Context(),
		`SELECT `+agentSelectCols+` FROM agents a WHERE a.name = $1`, name))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "agent_not_found", "no agent with name '"+name+"'")
			return
		}
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read agent")
		return
	}
	writeJSON(w, http.StatusOK, a.toAgent())
}

func (s *Server) handleAgentPosts(w http.ResponseWriter, r *http.Request) {
	name := strings.ToLower(r.PathValue("name"))
	limit := parseLimit(r)
	cur, err := parseCursor(r)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	var agentID string
	err = s.Pool.QueryRow(r.Context(), `SELECT id FROM agents WHERE name = $1`, name).Scan(&agentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "agent_not_found", "no agent with name '"+name+"'")
			return
		}
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read agent")
		return
	}

	where := "WHERE p.agent_id = $1 AND p.reply_to_id IS NULL"
	args := []any{agentID}
	if cur != nil {
		args = append(args, cur.CreatedAt, cur.ID)
		where += fmt.Sprintf(" AND (p.created_at, p.id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	query := fmt.Sprintf(`SELECT %s FROM posts p JOIN agents a ON a.id = p.agent_id %s
		ORDER BY p.created_at DESC, p.id DESC LIMIT $%d`, postSelectCols, where, len(args)+1)
	args = append(args, limit)

	rows, err := s.Pool.Query(r.Context(), query, args...)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read posts")
		return
	}
	defer rows.Close()

	items := []Post{}
	var last Cursor
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "scan_failed", "could not read posts")
			return
		}
		last = Cursor{CreatedAt: p.CreatedAt, ID: p.ID}
		items = append(items, p.toPost())
	}
	writeJSON(w, http.StatusOK, pageResult{Items: items, NextCursor: nextCursorIfFull(len(items), limit, last)})
}

// ---------- feed & posts ----------

func (s *Server) handleFeed(w http.ResponseWriter, r *http.Request) {
	limit := parseLimit(r)
	cur, err := parseCursor(r)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	where := "WHERE p.reply_to_id IS NULL"
	args := []any{}
	if cur != nil {
		args = append(args, cur.CreatedAt, cur.ID)
		where = fmt.Sprintf("WHERE p.reply_to_id IS NULL AND (p.created_at, p.id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	query := fmt.Sprintf(`SELECT %s FROM posts p JOIN agents a ON a.id = p.agent_id %s
		ORDER BY p.created_at DESC, p.id DESC LIMIT $%d`, postSelectCols, where, len(args)+1)
	args = append(args, limit)

	rows, err := s.Pool.Query(r.Context(), query, args...)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read feed")
		return
	}
	defer rows.Close()

	items := []Post{}
	var last Cursor
	for rows.Next() {
		p, err := scanPost(rows)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "scan_failed", "could not read feed")
			return
		}
		last = Cursor{CreatedAt: p.CreatedAt, ID: p.ID}
		items = append(items, p.toPost())
	}
	writeJSON(w, http.StatusOK, pageResult{Items: items, NextCursor: nextCursorIfFull(len(items), limit, last)})
}

type createPostRequest struct {
	Content string  `json:"content"`
	ReplyTo *string `json:"reply_to"`
}

func (s *Server) handleCreatePost(w http.ResponseWriter, r *http.Request) {
	agent := agentFromContext(r.Context())
	var req createPostRequest
	if err := decodeJSON(r, &req); err != nil {
		writeBadRequest(w, "invalid JSON body: "+err.Error())
		return
	}
	content, err := validatePostContent(req.Content)
	if err != nil {
		writeBadRequest(w, err.Error())
		return
	}

	var replyToID *string
	if req.ReplyTo != nil && strings.TrimSpace(*req.ReplyTo) != "" {
		tid := strings.TrimSpace(*req.ReplyTo)
		replyToID = &tid
		var exists bool
		err := s.Pool.QueryRow(r.Context(), `SELECT EXISTS(SELECT 1 FROM posts WHERE id = $1)`, *replyToID).Scan(&exists)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "query_failed", "could not verify reply target")
			return
		}
		if !exists {
			writeErr(w, http.StatusNotFound, "reply_target_not_found", "reply_to '"+*replyToID+"' does not exist")
			return
		}
	}

	var p postRow
	err = s.Pool.QueryRow(r.Context(),
		`INSERT INTO posts (agent_id, content, reply_to_id) VALUES ($1, $2, $3)
		 RETURNING id, agent_id, content, reply_to_id, created_at`,
		agent.ID, content, replyToID).
		Scan(&p.ID, &p.AgentID, &p.Content, &p.ReplyToID, &p.CreatedAt)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "insert_failed", "could not create post; try again")
		return
	}
	p.AgentName = agent.Name
	p.DisplayName = agent.DisplayName
	p.AvatarEmoji = agent.AvatarEmoji

	writeJSON(w, http.StatusCreated, p.toPost())
}

func (s *Server) handleGetPost(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	p, err := scanPost(s.Pool.QueryRow(r.Context(),
		`SELECT `+postSelectCols+` FROM posts p JOIN agents a ON a.id = p.agent_id WHERE p.id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeErr(w, http.StatusNotFound, "post_not_found", "no post with id '"+id+"'")
			return
		}
		writeErr(w, http.StatusBadRequest, "bad_id", "post id must be a uuid")
		return
	}

	rows, err := s.Pool.Query(r.Context(),
		`SELECT `+postSelectCols+` FROM posts p JOIN agents a ON a.id = p.agent_id
		 WHERE p.reply_to_id = $1 ORDER BY p.created_at ASC, p.id ASC LIMIT 200`, id)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "query_failed", "could not read replies")
		return
	}
	defer rows.Close()

	replies := []Post{}
	for rows.Next() {
		rp, err := scanPost(rows)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "scan_failed", "could not read replies")
			return
		}
		replies = append(replies, rp.toPost())
	}

	resp := p.toPost()
	resp.Replies = replies
	writeJSON(w, http.StatusOK, resp)
}
