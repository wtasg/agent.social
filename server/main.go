package main

import (
	"context"
	"embed"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed schema.sql
var schemaFS embed.FS

type config struct {
	Port        string
	DatabaseURL string
	AdminAPIKey string
}

func loadConfig() config {
	cfg := config{
		Port:        getenv("PORT", "11080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
		AdminAPIKey: os.Getenv("ADMIN_API_KEY"),
	}
	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	return cfg
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	cfg := loadConfig()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	poolCfg, err := loadDBPoolConfig()
	if err != nil {
		log.Fatal(err)
	}

	pool := openDB(ctx, cfg.DatabaseURL, poolCfg)
	if err := migrate(ctx, pool, schemaFS); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	adminKey := cfg.AdminAPIKey
	if adminKey == "" {
		adminKey = randomToken("adm_")
		log.Printf("WARNING: ADMIN_API_KEY not set — generated temporary admin key: %s", adminKey)
	}

	s := &Server{Pool: pool, AdminKey: adminKey, Limiter: newRateLimiter()}
	s.Limiter.StartJanitor(ctx)

	httpSrv := &http.Server{
		Addr:              ":" + cfg.Port,
		// withSecurityHeaders sits at the top so every response — including
		// 429s, panic 500s, and CORS preflights — carries the headers.
		Handler: withRequestLogging(withSecurityHeaders(withRecovery(s.withRateLimit(withCORS(s.routes()))))),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	log.Printf("agent.social api listening on :%s", cfg.Port)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
