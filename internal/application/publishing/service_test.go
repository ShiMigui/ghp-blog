package publishing_test

import (
	"context"
	"errors"
	"testing"

	"github.com/ShiMigui/ghp-blog/internal/application/fakes"
	"github.com/ShiMigui/ghp-blog/internal/application/publishing"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

func newService() (*publishing.Service, *fakes.PostRepository, *fakes.TagRepository) {
	posts, tags := fakes.NewPostRepository(), fakes.NewTagRepository()
	return publishing.NewService(posts, tags, nil), posts, tags
}

func TestCreatePostGeneratesSlugAndReusesTags(t *testing.T) {
	svc, _, tags := newService()
	ctx := context.Background()
	author := valueobjects.NewUserID()
	in := publishing.PostInput{
		Title:    "Introdução ao GHP",
		Content:  "# Olá\n\nTexto.",
		TagNames: []string{"GHP", "Go", "ghp"},
	}
	first, err := svc.CreatePost(ctx, author, in)
	if err != nil {
		t.Fatal(err)
	}
	if first.Slug().String() != "introducao-ao-ghp" {
		t.Fatalf("unexpected slug: %q", first.Slug())
	}
	if first.IsPublished() {
		t.Fatal("new post must be a draft")
	}
	if len(first.Tags()) != 2 {
		t.Fatalf("duplicate tags were not removed: %+v", first.Tags())
	}
	all, err := tags.ListAll(ctx)
	if err != nil || len(all) != 2 {
		t.Fatalf("expected two tags, got %d (%v)", len(all), err)
	}
	second, err := svc.CreatePost(ctx, author, in)
	if err != nil {
		t.Fatal(err)
	}
	if second.Slug().String() != "introducao-ao-ghp-2" {
		t.Fatalf("slug uniqueness failed: %q", second.Slug())
	}
}

func TestDraftsNeverAppearInPublicQueries(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	post, err := svc.CreatePost(ctx, valueobjects.NewUserID(), publishing.PostInput{
		Title: "Rascunho", Slug: "rascunho", Content: "texto", TagNames: []string{"Go"},
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := valueobjects.NewPagination(1, 10)
	if err != nil {
		t.Fatal(err)
	}
	public, err := svc.ListPublished(ctx, page)
	if err != nil || len(public) != 0 {
		t.Fatalf("draft leaked into public list: %d %v", len(public), err)
	}
	slug, err := valueobjects.NewPostSlug(post.Slug().String())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetPublishedBySlug(ctx, slug); !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("draft slug is publicly resolvable: %v", err)
	}
	tagSlug, err := valueobjects.NewTagSlug("go")
	if err != nil {
		t.Fatal(err)
	}
	byTag, err := svc.ListPublishedByTag(ctx, tagSlug, page)
	if err != nil || len(byTag) != 0 {
		t.Fatalf("draft leaked into tag list: %d %v", len(byTag), err)
	}
	if err := svc.PublishPost(ctx, post.ID()); err != nil {
		t.Fatal(err)
	}
	public, err = svc.ListPublished(ctx, page)
	if err != nil || len(public) != 1 {
		t.Fatalf("published post missing: %d %v", len(public), err)
	}
	resolved, err := svc.GetPublishedBySlug(ctx, slug)
	if err != nil || !resolved.ID().Equal(post.ID()) {
		t.Fatalf("published slug not resolvable: %v", err)
	}
}

func TestUnpublishRemovesPublicVisibility(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	post, err := svc.CreatePost(ctx, valueobjects.NewUserID(), publishing.PostInput{
		Title: "Publicado", Slug: "publicado", Content: "texto", Published: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !post.IsPublished() || post.PublishedAt() == nil {
		t.Fatal("post was not published")
	}
	if err := svc.UnpublishPost(ctx, post.ID()); err != nil {
		t.Fatal(err)
	}
	updated, err := svc.GetByID(ctx, post.ID())
	if err != nil {
		t.Fatal(err)
	}
	if updated.IsPublished() || updated.PublishedAt() != nil {
		t.Fatal("unpublish did not clear publication state")
	}
}

func TestCreateTagRejectsDuplicates(t *testing.T) {
	svc, _, _ := newService()
	ctx := context.Background()
	if _, err := svc.CreateTag(ctx, publishing.TagInput{Name: "GHP"}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateTag(ctx, publishing.TagInput{Name: "GHP"}); !errors.Is(err, domainerrors.ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}
