package comments_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ShiMigui/ghp-blog/internal/application/comments"
	"github.com/ShiMigui/ghp-blog/internal/application/fakes"
	"github.com/ShiMigui/ghp-blog/internal/application/publishing"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

func newService(t *testing.T) (*comments.Service, *publishing.Service) {
	t.Helper()
	posts, tags := fakes.NewPostRepository(), fakes.NewTagRepository()
	publishingSvc := publishing.NewService(posts, tags, nil)
	return comments.NewService(fakes.NewCommentRepository(), posts, nil), publishingSvc
}

func TestOnlyPublishedPostsAcceptComments(t *testing.T) {
	ctx := context.Background()
	commentSvc, publishingSvc := newService(t)
	if _, err := publishingSvc.CreatePost(ctx, valueobjects.NewUserID(), publishing.PostInput{
		Title: "Rascunho", Slug: "rascunho", Content: "texto",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := commentSvc.Create(ctx, "rascunho", "Maria", "Olá"); !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("draft accepted a comment: %v", err)
	}
	if _, err := publishingSvc.CreatePost(ctx, valueobjects.NewUserID(), publishing.PostInput{
		Title: "Público", Slug: "publico", Content: "texto", Published: true,
	}); err != nil {
		t.Fatal(err)
	}
	comment, err := commentSvc.Create(ctx, "publico", "Maria", "Olá")
	if err != nil {
		t.Fatal(err)
	}
	if comment.Status() != valueobjects.CommentPending || comment.IsPublic() {
		t.Fatal("new comment must be pending")
	}
}

func TestModerationControlsPublicVisibility(t *testing.T) {
	ctx := context.Background()
	commentSvc, publishingSvc := newService(t)
	if _, err := publishingSvc.CreatePost(ctx, valueobjects.NewUserID(), publishing.PostInput{
		Title: "Público", Slug: "publico", Content: "texto", Published: true,
	}); err != nil {
		t.Fatal(err)
	}
	comment, err := commentSvc.Create(ctx, "publico", "Maria", "Ótimo!")
	if err != nil {
		t.Fatal(err)
	}
	page, err := valueobjects.NewPagination(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	public, err := commentSvc.ListApproved(ctx, comment.PostID(), page)
	if err != nil || len(public) != 0 {
		t.Fatalf("pending comment is public: %d %v", len(public), err)
	}
	pending, err := commentSvc.ListPending(ctx, page)
	if err != nil || len(pending) != 1 {
		t.Fatalf("pending list: %d %v", len(pending), err)
	}
	if err := commentSvc.Moderate(ctx, comment.ID(), "approve"); err != nil {
		t.Fatal(err)
	}
	public, err = commentSvc.ListApproved(ctx, comment.PostID(), page)
	if err != nil || len(public) != 1 || !public[0].IsPublic() {
		t.Fatalf("approved comment is not public: %d %v", len(public), err)
	}
	if err := commentSvc.Moderate(ctx, comment.ID(), "reject"); err != nil {
		t.Fatal(err)
	}
	public, err = commentSvc.ListApproved(ctx, comment.PostID(), page)
	if err != nil || len(public) != 0 {
		t.Fatalf("rejected comment is still public: %d %v", len(public), err)
	}
	if err := commentSvc.Moderate(ctx, comment.ID(), "unknown"); err == nil {
		t.Fatal("unknown moderation action accepted")
	}
}
