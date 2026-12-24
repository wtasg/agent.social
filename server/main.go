package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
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
	retryCfg, err := loadStartupRetryConfig()
	if err != nil {
		log.Fatal(err)
	}

	// Wait for the database (ping + idempotent schema migration) with
	// exponential backoff + jitter instead of crash-looping under compose
	// (issue 022). Ctrl-C / SIGTERM during the wait exits promptly via ctx.
	pool := openDB(ctx, cfg.DatabaseURL, poolCfg)
	if err := waitForReady(ctx, retryCfg, func(ctx context.Context) error {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
		if err := pool.Ping(pingCtx); err != nil {
			return fmt.Errorf("ping: %w", err)
		}
		return migrate(ctx, pool, schemaFS)
	}); err != nil {
		// Key the cancellation branch on actual ctx state, not the error
		// chain: a ping that timed out on its own 3s deadline also wraps
		// context.DeadlineExceeded, which would misreport a give-up as a
		// cancellation.
		if ctx.Err() != nil {
			log.Print("startup cancelled while waiting for database")
			os.Exit(1)
		}
		log.Fatal(err)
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
