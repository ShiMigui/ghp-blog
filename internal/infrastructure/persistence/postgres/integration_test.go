package postgres_test

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/application/comments"
	"github.com/ShiMigui/ghp-blog/internal/application/identity"
	"github.com/ShiMigui/ghp-blog/internal/application/markdown"
	"github.com/ShiMigui/ghp-blog/internal/application/publishing"
	"github.com/ShiMigui/ghp-blog/internal/config"
	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
	mdinfra "github.com/ShiMigui/ghp-blog/internal/infrastructure/markdown"
	"github.com/ShiMigui/ghp-blog/internal/infrastructure/persistence/postgres"
	"github.com/ShiMigui/ghp-blog/internal/infrastructure/security"
)

func testConfig() config.Database {
	return config.Database{
		Host:     envOr("TEST_DB_HOST", "127.0.0.1"),
		Port:     envOr("TEST_DB_PORT", "55433"),
		Name:     envOr("TEST_DB_NAME", "blog_test"),
		User:     envOr("TEST_DB_USER", "blog"),
		Password: envOr("TEST_DB_PASS", "blog"),
		SSLMode:  "disable",
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func TestRepositoriesAgainstPostgres(t *testing.T) {
	if os.Getenv("INTEGRATION_DB") == "" {
		t.Skip("set INTEGRATION_DB=1 to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	pool, err := postgres.Open(ctx, testConfig(), "migrations", logger)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `
		TRUNCATE TABLE sessions, comments, post_tags, tags, posts, users CASCADE`); err != nil {
		t.Fatal(err)
	}

	users := postgres.NewUserRepository(pool)
	posts := postgres.NewPostRepository(pool)
	tags := postgres.NewTagRepository(pool)
	commentsRepo := postgres.NewCommentRepository(pool)
	sessions := postgres.NewSessionRepository(pool)

	username := valueobjects.MustUsername("root")
	hasher := security.Hasher{}
	hash, err := hasher.Hash(ctx, "senha-forte")
	if err != nil {
		t.Fatal(err)
	}
	user, err := entities.NewUser(valueobjects.NewUserID(), username, hash, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := users.Save(ctx, user); err != nil {
		t.Fatal(err)
	}

	identitySvc, err := identity.NewService(users, sessions, hasher, time.Hour, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	if err := identitySvc.InitializeRootUser(ctx, "root", "senha-forte"); err != nil {
		t.Fatal(err)
	}
	sessionID, err := identitySvc.Authenticate(ctx, "root", "senha-forte")
	if err != nil || sessionID == "" {
		t.Fatalf("authenticate: %q %v", sessionID, err)
	}
	loaded, err := identitySvc.UserFromSession(ctx, sessionID)
	if err != nil || !loaded.ID().Equal(user.ID()) {
		t.Fatalf("session lookup: %v", err)
	}
	if err := identitySvc.Logout(ctx, sessionID); err != nil {
		t.Fatal(err)
	}

	publishingSvc := publishing.NewService(posts, tags, time.Now)
	draft, err := publishingSvc.CreatePost(ctx, user.ID(), publishing.PostInput{
		Title: "Rascunho integrado", Content: "# Rascunho", TagNames: []string{"GHP"},
	})
	if err != nil {
		t.Fatal(err)
	}
	published, err := publishingSvc.CreatePost(ctx, user.ID(), publishing.PostInput{
		Title: "Artigo integrado", Content: "# Artigo\n\nTexto", TagNames: []string{"GHP", "Go"}, Published: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if draft.Slug().String() == published.Slug().String() {
		t.Fatal("slugs collided")
	}
	page, err := valueobjects.NewPagination(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	public, err := publishingSvc.ListPublished(ctx, page)
	if err != nil || len(public) != 1 {
		t.Fatalf("draft leaked: %d %v", len(public), err)
	}
	tagSlug, err := valueobjects.NewTagSlug("ghp")
	if err != nil {
		t.Fatal(err)
	}
	byTag, err := publishingSvc.ListPublishedByTag(ctx, tagSlug, page)
	if err != nil || len(byTag) != 1 {
		t.Fatalf("tag listing: %d %v", len(byTag), err)
	}
	related, err := publishingSvc.Related(ctx, published.ID(), 3)
	if err != nil || len(related) != 0 {
		t.Fatalf("related posts: %d %v", len(related), err)
	}

	commentSvc := comments.NewService(commentsRepo, posts, time.Now)
	comment, err := commentSvc.Create(ctx, published.Slug().String(), "Maria", "Ótimo artigo")
	if err != nil {
		t.Fatal(err)
	}
	pending, err := commentSvc.ListPending(ctx, page)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending comments: %d %v", len(pending), err)
	}
	if err := commentSvc.Moderate(ctx, comment.ID(), "approve"); err != nil {
		t.Fatal(err)
	}
	approved, err := commentSvc.ListApproved(ctx, published.ID(), page)
	if err != nil || len(approved) != 1 || !approved[0].IsPublic() {
		t.Fatalf("approved comments: %d %v", len(approved), err)
	}
	if _, err := commentSvc.Create(ctx, draft.Slug().String(), "Maria", "Comentário"); !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("draft accepted a comment: %v", err)
	}

	renderer := markdown.NewService(mdinfra.NewRenderer())
	html, err := renderer.Render(published.Content().String())
	if err != nil {
		t.Fatal(err)
	}
	if html == "" {
		t.Fatal("empty rendered HTML")
	}

	if err := publishingSvc.UnpublishPost(ctx, published.ID()); err != nil {
		t.Fatal(err)
	}
	public, err = publishingSvc.ListPublished(ctx, page)
	if err != nil || len(public) != 0 {
		t.Fatalf("unpublished post still public: %d %v", len(public), err)
	}
}
