// Package postgres implements the repository contracts with pgx/v5 and
// applies versioned Goose migrations at startup.
package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/ShiMigui/ghp-blog/internal/config"
)

// Open creates a pgx pool, waits for database readiness and runs migrations.
func Open(ctx context.Context, cfg config.Database, migrationsPath string, logger *slog.Logger) (*pgxpool.Pool, error) {
	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.User, cfg.Password),
		Host:   fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Path:   "/" + cfg.Name,
	}
	query := dsn.Query()
	query.Set("sslmode", cfg.SSLMode)
	dsn.RawQuery = query.Encode()

	poolConfig, err := pgxpool.ParseConfig(dsn.String())
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, err
	}

	const attempts = 30
	for attempt := 1; attempt <= attempts; attempt++ {
		if err := pool.Ping(ctx); err == nil {
			break
		} else if attempt == attempts {
			pool.Close()
			return nil, fmt.Errorf("postgres unavailable after %d attempts: %w", attempts, err)
		}
		logger.Info("waiting for database", "attempt", attempt)
		select {
		case <-ctx.Done():
			pool.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}

	goose.SetLogger(goose.NopLogger())
	if err := goose.SetDialect("postgres"); err != nil {
		pool.Close()
		return nil, err
	}
	migrationDB := stdlib.OpenDBFromPool(pool)
	defer migrationDB.Close()
	if err := goose.UpContext(ctx, migrationDB, migrationsPath); err != nil {
		pool.Close()
		return nil, fmt.Errorf("migrate postgres: %w", err)
	}
	return pool, nil
}
