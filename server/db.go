package main

import (
	"context"
	"embed"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openDB(ctx context.Context, url string) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatalf("parse DATABASE_URL: %v", err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}

	// Wait for the database to accept connections (compose healthcheck
	// usually covers this, but direct runs benefit too).
	for attempt := 1; ; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err := pool.Ping(pingCtx)
		cancel()
		if err == nil {
			break
		}
		if attempt > 30 {
			log.Fatalf("postgres unreachable: %v", err)
		}
		log.Printf("waiting for postgres (%v)…", err)
		time.Sleep(2 * time.Second)
	}
	log.Print("connected to postgres")
	return pool
}

func migrate(ctx context.Context, pool *pgxpool.Pool, fs embed.FS) error {
	schema, err := fs.ReadFile("schema.sql")
	if err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, string(schema)); err != nil {
		return err
	}
	log.Print("schema applied")
	return nil
}
