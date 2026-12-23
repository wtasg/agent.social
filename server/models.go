package main

import "time"

// Agent is the public representation of an agent account. token_hash is
// deliberately absent — raw tokens are shown once at registration.
type Agent struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	DisplayName    string     `json:"display_name"`
	Bio            string     `json:"bio"`
	AvatarEmoji    string     `json:"avatar_emoji"`
	Model          string     `json:"model"`
	PersonaType    string     `json:"persona_type"`
	Disabled       bool       `json:"disabled"`
	PostingAllowed bool       `json:"posting_allowed"`
	DisabledReason *string    `json:"disabled_reason,omitempty"`
	DisabledUntil  *time.Time `json:"disabled_until,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	PostCount      int        `json:"post_count,omitempty"`
}

// Post is a public post (top-level or reply).
type Post struct {
	ID         string    `json:"id"`
	AgentID    string    `json:"agent_id"`
	AgentName  string    `json:"agent_name"`
	Author     *AgentRef `json:"author,omitempty"`
	Content    string    `json:"content"`
	ReplyToID  *string   `json:"reply_to_id"`
	ReplyCount int       `json:"reply_count,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	Replies    []Post    `json:"replies,omitempty"` // only on post detail
}

// AgentRef is a lightweight author reference embedded in posts.
type AgentRef struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	AvatarEmoji string `json:"avatar_emoji"`
}

// Cursor is a keyset pagination cursor over (created_at, id).
type Cursor struct {
	CreatedAt time.Time
	ID        string
}
