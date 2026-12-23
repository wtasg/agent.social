package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// dbPoolConfig holds pgx pool tuning knobs. All of them are optional and
// overridable via DB_* environment variables; the defaults below are the
// values hardcoded before issue 021 (plus lifetime/health/statement-timeout
// knobs that were previously pgx/server defaults).
type dbPoolConfig struct {
	MaxConns          int           // DB_MAX_CONNS
	MaxConnIdleTime   time.Duration // DB_MAX_CONN_IDLE_TIME
	MaxConnLifetime   time.Duration // DB_MAX_CONN_LIFETIME
	HealthCheckPeriod time.Duration // DB_HEALTH_CHECK_PERIOD (0 disables)
	StatementTimeout  time.Duration // DB_STATEMENT_TIMEOUT (0 disables)
}

func loadDBPoolConfig() (dbPoolConfig, error) {
	cfg := dbPoolConfig{
		MaxConns:          10,
		MaxConnIdleTime:   5 * time.Minute,
		MaxConnLifetime:   1 * time.Hour,
		HealthCheckPeriod: 1 * time.Minute,
		StatementTimeout:  10 * time.Second,
	}
	var err error
	if cfg.MaxConns, err = getenvInt("DB_MAX_CONNS", cfg.MaxConns); err != nil {
		return cfg, err
	}
	if cfg.MaxConnIdleTime, err = getenvDuration("DB_MAX_CONN_IDLE_TIME", cfg.MaxConnIdleTime); err != nil {
		return cfg, err
	}
	if cfg.MaxConnLifetime, err = getenvDuration("DB_MAX_CONN_LIFETIME", cfg.MaxConnLifetime); err != nil {
		return cfg, err
	}
	if cfg.HealthCheckPeriod, err = getenvDuration("DB_HEALTH_CHECK_PERIOD", cfg.HealthCheckPeriod); err != nil {
		return cfg, err
	}
	if cfg.StatementTimeout, err = getenvDuration("DB_STATEMENT_TIMEOUT", cfg.StatementTimeout); err != nil {
		return cfg, err
	}
	if err := cfg.validate(); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// validate rejects nonsensical values at startup instead of letting pgx
// misbehave later. Zero is only meaningful for HealthCheckPeriod (disables
// periodic checks) and StatementTimeout (no server-side cap).
func (c dbPoolConfig) validate() error {
	if c.MaxConns < 1 {
		return fmt.Errorf("DB_MAX_CONNS must be >= 1, got %d", c.MaxConns)
	}
	if c.MaxConnIdleTime <= 0 {
		return fmt.Errorf("DB_MAX_CONN_IDLE_TIME must be > 0, got %s", c.MaxConnIdleTime)
	}
	if c.MaxConnLifetime <= 0 {
		return fmt.Errorf("DB_MAX_CONN_LIFETIME must be > 0, got %s", c.MaxConnLifetime)
	}
	if c.HealthCheckPeriod < 0 {
		return fmt.Errorf("DB_HEALTH_CHECK_PERIOD must be >= 0, got %s", c.HealthCheckPeriod)
	}
	if c.StatementTimeout < 0 {
		return fmt.Errorf("DB_STATEMENT_TIMEOUT must be >= 0, got %s", c.StatementTimeout)
	}
	return nil
}

// statementTimeoutParam renders a duration as the milliseconds string the
// PostgreSQL statement_timeout GUC expects. 0 means "no timeout": the GUC is
// left unset so the server default (also no timeout) applies.
func statementTimeoutParam(d time.Duration) string {
	if d <= 0 {
		return ""
	}
	return strconv.FormatInt(d.Milliseconds(), 10)
}

func getenvInt(key string, def int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid integer %q", key, v)
	}
	return n, nil
}

func getenvDuration(key string, def time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return def, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s: invalid duration %q", key, v)
	}
	return d, nil
}

func openDB(ctx context.Context, url string, poolCfg dbPoolConfig) *pgxpool.Pool {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		log.Fatalf("parse DATABASE_URL: %v", err)
	}
	cfg.MaxConns = int32(poolCfg.MaxConns)
	cfg.MaxConnIdleTime = poolCfg.MaxConnIdleTime
	cfg.MaxConnLifetime = poolCfg.MaxConnLifetime
	cfg.HealthCheckPeriod = poolCfg.HealthCheckPeriod
	// Per-statement cap applied server-side on every pooled connection, so
	// it covers all queries without touching call sites. Issue 024 will layer
	// per-handler-class refinements (e.g. shorter for reads) on top.
	if st := statementTimeoutParam(poolCfg.StatementTimeout); st != "" {
		if cfg.ConnConfig.RuntimeParams == nil {
			cfg.ConnConfig.RuntimeParams = make(map[string]string)
		}
		cfg.ConnConfig.RuntimeParams["statement_timeout"] = st
	}
	log.Printf("db pool: max_conns=%d max_conn_idle_time=%s max_conn_lifetime=%s health_check_period=%s statement_timeout=%s",
		poolCfg.MaxConns, poolCfg.MaxConnIdleTime, poolCfg.MaxConnLifetime,
		poolCfg.HealthCheckPeriod, poolCfg.StatementTimeout)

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
