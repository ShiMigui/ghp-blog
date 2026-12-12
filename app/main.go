// Command app is the composition root for the GHP blog. All HTML pages live
// in .ghp files; this file only wires dependencies and starts the server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/application"
	"github.com/ShiMigui/ghp-blog/internal/application/comments"
	"github.com/ShiMigui/ghp-blog/internal/application/identity"
	"github.com/ShiMigui/ghp-blog/internal/application/markdown"
	"github.com/ShiMigui/ghp-blog/internal/application/media"
	"github.com/ShiMigui/ghp-blog/internal/application/publishing"
	"github.com/ShiMigui/ghp-blog/internal/config"
	mdinfra "github.com/ShiMigui/ghp-blog/internal/infrastructure/markdown"
	mediainfra "github.com/ShiMigui/ghp-blog/internal/infrastructure/media"
	"github.com/ShiMigui/ghp-blog/internal/infrastructure/persistence/postgres"
	"github.com/ShiMigui/ghp-blog/internal/infrastructure/security"
	"github.com/ShiMigui/ghp-blog/internal/seed"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel(cfg.LogLevel)}))

	pool, err := postgres.Open(ctx, cfg.Database, migrationsPath(), logger)
	if err != nil {
		logger.Error("database startup failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	users := postgres.NewUserRepository(pool)
	posts := postgres.NewPostRepository(pool)
	tags := postgres.NewTagRepository(pool)
	commentRepo := postgres.NewCommentRepository(pool)
	sessions := postgres.NewSessionRepository(pool)

	hasher := security.Hasher{}
	identitySvc, err := identity.NewService(users, sessions, hasher, cfg.SessionTTL, time.Now)
	if err != nil {
		logger.Error("identity startup failed", "error", err)
		os.Exit(1)
	}

	storage, err := mediainfra.NewLocalStorage(cfg.StoragePath)
	if err != nil {
		logger.Error("storage startup failed", "error", err)
		os.Exit(1)
	}

	container := &application.Container{
		Config:     cfg,
		Users:      users,
		Posts:      posts,
		Tags:       tags,
		Comments:   commentRepo,
		Sessions:   sessions,
		Hasher:     hasher,
		Identity:   identitySvc,
		Publishing: publishing.NewService(posts, tags, time.Now),
		Comment:    comments.NewService(commentRepo, posts, time.Now),
		Media:      media.NewService(mediainfra.Validator{}, storage, cfg.MaxUploadSize),
		Markdown:   markdown.NewService(mdinfra.NewRenderer()),
	}

	if err := identitySvc.InitializeRootUser(ctx, cfg.RootName, cfg.RootPassword); err != nil {
		logger.Error("root bootstrap failed", "error", err)
		os.Exit(1)
	}
	if err := seed.Run(ctx, container, logger); err != nil {
		logger.Error("seed failed", "error", err)
		os.Exit(1)
	}

	go pruneSessions(ctx, sessions, logger)

	csrf := security.NewCSRF(cfg.SessionSecret, cfg.CookieSecure)
	mux := NewServer()
	mux.Handle("GET /public/", http.StripPrefix("/public/", http.FileServer(http.Dir(cfg.PublicPath))))
	handler := withMiddleware(mux, middlewareConfig{
		container: container,
		csrf:      csrf,
		limiter:   security.NewLimiter(cfg.RateLimit, time.Minute),
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	go func() {
		logger.Info("server listening", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown failed", "error", err)
	}
}

func logLevel(raw string) slog.Level {
	switch strings.ToLower(raw) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func migrationsPath() string {
	if raw := os.Getenv("MIGRATIONS_PATH"); raw != "" {
		return raw
	}
	executable, err := os.Executable()
	if err == nil {
		candidate := filepath.Join(filepath.Dir(executable), "migrations")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "internal/infrastructure/persistence/postgres/migrations"
}

func pruneSessions(ctx context.Context, sessions *postgres.SessionRepository, logger *slog.Logger) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := sessions.DeleteExpired(ctx, time.Now()); err != nil {
				logger.Warn("session cleanup failed", "error", err)
			}
		}
	}
}
