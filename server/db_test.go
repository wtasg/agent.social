package main

import (
	"testing"
	"time"
)

func TestLoadDBPoolConfigDefaults(t *testing.T) {
	// Explicitly blank every knob (empty string == unset for our getters),
	// so a stray DB_* in the ambient environment can't skew this test.
	for _, k := range []string{"DB_MAX_CONNS", "DB_MAX_CONN_IDLE_TIME", "DB_MAX_CONN_LIFETIME", "DB_HEALTH_CHECK_PERIOD", "DB_STATEMENT_TIMEOUT"} {
		t.Setenv(k, "")
	}
	cfg, err := loadDBPoolConfig()
	if err != nil {
		t.Fatalf("defaults should load cleanly: %v", err)
	}
	want := dbPoolConfig{
		MaxConns:          10,
		MaxConnIdleTime:   5 * time.Minute,
		MaxConnLifetime:   1 * time.Hour,
		HealthCheckPeriod: 1 * time.Minute,
		StatementTimeout:  10 * time.Second,
	}
	if cfg != want {
		t.Errorf("defaults = %+v, want %+v", cfg, want)
	}
}

func TestLoadDBPoolConfigEnvOverrides(t *testing.T) {
	t.Setenv("DB_MAX_CONNS", "25")
	t.Setenv("DB_MAX_CONN_IDLE_TIME", "90s")
	t.Setenv("DB_MAX_CONN_LIFETIME", "2h")
	t.Setenv("DB_HEALTH_CHECK_PERIOD", "30s")
	t.Setenv("DB_STATEMENT_TIMEOUT", "3s")

	cfg, err := loadDBPoolConfig()
	if err != nil {
		t.Fatalf("overrides should load cleanly: %v", err)
	}
	want := dbPoolConfig{
		MaxConns:          25,
		MaxConnIdleTime:   90 * time.Second,
		MaxConnLifetime:   2 * time.Hour,
		HealthCheckPeriod: 30 * time.Second,
		StatementTimeout:  3 * time.Second,
	}
	if cfg != want {
		t.Errorf("cfg = %+v, want %+v", cfg, want)
	}
}

func TestLoadDBPoolConfigRejectsBadValues(t *testing.T) {
	cases := []struct {
		name string
		env  [2]string // key, value
	}{
		{"max conns not a number", [2]string{"DB_MAX_CONNS", "lots"}},
		{"max conns zero", [2]string{"DB_MAX_CONNS", "0"}},
		{"max conns negative", [2]string{"DB_MAX_CONNS", "-3"}},
		{"idle time not a duration", [2]string{"DB_MAX_CONN_IDLE_TIME", "5minutes"}},
		{"idle time zero", [2]string{"DB_MAX_CONN_IDLE_TIME", "0s"}},
		{"lifetime not a duration", [2]string{"DB_MAX_CONN_LIFETIME", "1h30"}},
		{"lifetime negative", [2]string{"DB_MAX_CONN_LIFETIME", "-1h"}},
		{"health check not a duration", [2]string{"DB_HEALTH_CHECK_PERIOD", "fast"}},
		{"health check negative", [2]string{"DB_HEALTH_CHECK_PERIOD", "-1m"}},
		{"statement timeout not a duration", [2]string{"DB_STATEMENT_TIMEOUT", "10 seconds"}},
		{"statement timeout negative", [2]string{"DB_STATEMENT_TIMEOUT", "-5s"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.env[0], tc.env[1])
			if _, err := loadDBPoolConfig(); err == nil {
				t.Errorf("%s=%q: expected error, got nil", tc.env[0], tc.env[1])
			}
		})
	}
}

func TestLoadDBPoolConfigZeroMeansDisabled(t *testing.T) {
	// 0 is legitimate for health check period (disabled) and statement
	// timeout (no server-side cap) — must not be rejected.
	t.Setenv("DB_HEALTH_CHECK_PERIOD", "0s")
	t.Setenv("DB_STATEMENT_TIMEOUT", "0s")
	cfg, err := loadDBPoolConfig()
	if err != nil {
		t.Fatalf("zero health-check/statement-timeout should be accepted: %v", err)
	}
	if cfg.HealthCheckPeriod != 0 || cfg.StatementTimeout != 0 {
		t.Errorf("expected zeros preserved, got %+v", cfg)
	}
}

func TestStatementTimeoutParam(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{10 * time.Second, "10000"},
		{500 * time.Millisecond, "500"},
		{90 * time.Second, "90000"},
		{0, ""},                // disabled: leave GUC unset
		{-1 * time.Second, ""}, // defensive: treat as unset
	}
	for _, tc := range cases {
		if got := statementTimeoutParam(tc.d); got != tc.want {
			t.Errorf("statementTimeoutParam(%s) = %q, want %q", tc.d, got, tc.want)
		}
	}
}
