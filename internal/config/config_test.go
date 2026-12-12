package config_test

import (
	"strings"
	"testing"

	"github.com/ShiMigui/ghp-blog/internal/config"
)

func withEnv(t *testing.T, values map[string]string) {
	t.Helper()
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func TestDevelopmentDefaults(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "3000" || cfg.MaxUploadSize != 5<<20 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestRateLimitValidation(t *testing.T) {
	t.Setenv("RATE_LIMIT", "12")
	cfg, err := config.Load()
	if err != nil || cfg.RateLimit != 12 {
		t.Fatalf("rate limit override failed: %+v %v", cfg, err)
	}
	t.Setenv("RATE_LIMIT", "0")
	if _, err := config.Load(); err == nil {
		t.Fatal("invalid rate limit accepted")
	}
}

func TestProductionRequiresStrongSecrets(t *testing.T) {
	withEnv(t, map[string]string{
		"APP_ENV":        "production",
		"DB_HOST":        "postgres",
		"DB_NAME":        "blog",
		"DB_USER":        "blog",
		"DB_PASS":        "strong-db-password",
		"ROOT_NAME":      "root",
		"ROOT_PASS":      "strong-root-password",
		"SESSION_SECRET": strings.Repeat("s", 40),
	})
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.CookieSecure || !cfg.IsProduction() {
		t.Fatal("production cookies must be secure")
	}
	t.Setenv("SESSION_SECRET", "too-short")
	if _, err := config.Load(); err == nil {
		t.Fatal("short production secret accepted")
	}
	t.Setenv("SESSION_SECRET", "replace-with-a-long-random-secret")
	if _, err := config.Load(); err == nil {
		t.Fatal("placeholder production secret accepted")
	}
}
