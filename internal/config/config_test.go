package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("GATEWAY_PORT", "")
	t.Setenv("UPSTREAM_URL", "")
	t.Setenv("ADMIN_TOKEN", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != 8080 || cfg.Addr() != ":8080" || cfg.IsProduction() {
		t.Fatalf("unexpected defaults %+v", cfg)
	}
}

func TestLoadRejectsBadPort(t *testing.T) {
	t.Setenv("GATEWAY_PORT", "99999")
	if _, err := Load(); err == nil {
		t.Fatal("out-of-range port should be rejected")
	}
	t.Setenv("GATEWAY_PORT", "not-a-number")
	if _, err := Load(); err == nil {
		t.Fatal("non-numeric port should be rejected")
	}
}

func TestLoadRejectsBadUpstream(t *testing.T) {
	t.Setenv("UPSTREAM_URL", "localhost:9000")
	if _, err := Load(); err == nil {
		t.Fatal("upstream without scheme should be rejected")
	}
}

func TestLoadProductionRequiresStrongAdminToken(t *testing.T) {
	t.Setenv("GATEWAY_ENV", "production")
	t.Setenv("ADMIN_TOKEN", "short")
	if _, err := Load(); err == nil {
		t.Fatal("short production admin token should be rejected")
	}
	t.Setenv("ADMIN_TOKEN", "a-long-enough-production-token")
	cfg, err := Load()
	if err != nil || !cfg.IsProduction() {
		t.Fatalf("cfg %+v err %v", cfg, err)
	}
}

func TestLoadRejectsBadLogLevel(t *testing.T) {
	t.Setenv("LOG_LEVEL", "shouty")
	if _, err := Load(); err == nil {
		t.Fatal("unknown log level should be rejected")
	}
}
