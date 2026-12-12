// Package config loads and validates application intent from the
// environment. It contains no database-vendor specifics.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EnvironmentDevelopment = "development"
	EnvironmentProduction  = "production"
)

type Database struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
	SSLMode  string
}

type Config struct {
	Environment   string
	Port          string
	Database      Database
	RootName      string
	RootPassword  string
	SessionSecret string
	SessionTTL    time.Duration
	CookieSecure  bool
	StoragePath   string
	MaxUploadSize int64
	PublicPath    string
	LogLevel      string
	RateLimit     int
}

func Load() (Config, error) {
	cfg := Config{
		Environment: get("APP_ENV", EnvironmentDevelopment),
		Port:        get("APP_PORT", "3000"),
		Database: Database{
			Host:     get("DB_HOST", "localhost"),
			Port:     get("DB_PORT", "5432"),
			Name:     get("DB_NAME", "blog"),
			User:     get("DB_USER", "blog"),
			Password: get("DB_PASS", "change-me"),
			SSLMode:  get("DB_SSLMODE", "disable"),
		},
		RootName:      get("ROOT_NAME", "root"),
		RootPassword:  get("ROOT_PASS", "change-me"),
		SessionSecret: get("SESSION_SECRET", ""),
		SessionTTL:    24 * time.Hour,
		CookieSecure:  parseBool("COOKIE_SECURE", false),
		StoragePath:   get("STORAGE_PATH", "storage/uploads"),
		MaxUploadSize: 5 << 20,
		PublicPath:    get("PUBLIC_PATH", "public"),
		LogLevel:      get("LOG_LEVEL", "info"),
		RateLimit:     5,
	}
	if raw := os.Getenv("RATE_LIMIT"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return Config{}, fmt.Errorf("RATE_LIMIT must be a positive integer")
		}
		cfg.RateLimit = n
	}
	if raw := os.Getenv("MAX_UPLOAD_SIZE"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n <= 0 {
			return Config{}, fmt.Errorf("MAX_UPLOAD_SIZE must be a positive integer")
		}
		cfg.MaxUploadSize = n
	}
	if raw := os.Getenv("SESSION_TTL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return Config{}, fmt.Errorf("SESSION_TTL must be a positive duration")
		}
		cfg.SessionTTL = d
	}
	if cfg.Environment == EnvironmentProduction {
		cfg.CookieSecure = true
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) IsProduction() bool { return c.Environment == EnvironmentProduction }

func (c Config) validate() error {
	if c.Port == "" {
		return errors.New("APP_PORT is required")
	}
	if c.Database.Host == "" || c.Database.Name == "" || c.Database.User == "" || c.Database.Password == "" {
		return errors.New("DB_HOST, DB_NAME, DB_USER and DB_PASS are required")
	}
	if !c.IsProduction() {
		return nil
	}
	placeholders := map[string]string{
		"DB_PASS":        c.Database.Password,
		"ROOT_PASS":      c.RootPassword,
		"SESSION_SECRET": c.SessionSecret,
	}
	for name, value := range placeholders {
		if value == "" || strings.Contains(strings.ToLower(value), "change-me") || strings.Contains(strings.ToLower(value), "replace-with") {
			return fmt.Errorf("%s must be set to a strong production value", name)
		}
	}
	if len(c.SessionSecret) < 32 {
		return errors.New("SESSION_SECRET must be at least 32 characters in production")
	}
	if c.RootName == "" {
		return errors.New("ROOT_NAME is required in production")
	}
	return nil
}

func get(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func parseBool(key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return fallback
	}
	return value
}
