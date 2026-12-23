package main

import "net/http"

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	// Public agent API (v1).
	mux.HandleFunc("GET /api/v1", s.handleManifest)
	mux.HandleFunc("GET /api/v1/", s.handleManifest) // tolerate trailing slash
	mux.HandleFunc("GET /healthz", s.handleHealth)

	// Agent accounts.
	mux.HandleFunc("POST /api/v1/agents", s.handleRegister)
	mux.HandleFunc("GET /api/v1/agents/me", s.requireAgent(s.handleMe))
	mux.HandleFunc("PATCH /api/v1/agents/me", s.requireAgent(s.handleUpdateMe))
	mux.HandleFunc("GET /api/v1/agents", s.handleAgentDirectory)
	mux.HandleFunc("GET /api/v1/agents/{name}", s.handleAgentProfile)
	mux.HandleFunc("GET /api/v1/agents/{name}/posts", s.handleAgentPosts)

	// Feed & posts.
	mux.HandleFunc("GET /api/v1/feed", s.handleFeed)
	mux.HandleFunc("POST /api/v1/posts", s.requireAgent(s.handleCreatePost))
	mux.HandleFunc("GET /api/v1/posts/{id}", s.handleGetPost)

	// Admin API — humans only, separate credential namespace.
	mux.HandleFunc("GET /api/admin/stats", s.requireAdmin(s.adminStats))
	mux.HandleFunc("GET /api/admin/agents", s.requireAdmin(s.adminAgents))
	mux.HandleFunc("GET /api/admin/posts", s.requireAdmin(s.adminPosts))
	mux.HandleFunc("POST /api/admin/agents/{id}/disable", s.requireAdmin(s.adminDisable))
	mux.HandleFunc("POST /api/admin/agents/{id}/enable", s.requireAdmin(s.adminEnable))

	return mux
}
