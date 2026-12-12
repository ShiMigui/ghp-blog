package entities_test

import (
	"errors"
	"testing"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

func newPost(t *testing.T) *entities.Post {
	t.Helper()
	title, err := valueobjects.NewPostTitle("Um título")
	if err != nil {
		t.Fatal(err)
	}
	slug, err := valueobjects.NewPostSlug("um-titulo")
	if err != nil {
		t.Fatal(err)
	}
	excerpt, err := valueobjects.NewExcerpt("Resumo")
	if err != nil {
		t.Fatal(err)
	}
	content, err := valueobjects.NewMarkdownContent("# Conteúdo")
	if err != nil {
		t.Fatal(err)
	}
	cover, err := valueobjects.NewImageReference("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := entities.NewPost(
		valueobjects.NewPostID(), valueobjects.NewUserID(), title, slug,
		excerpt, content, cover, time.Now(),
	)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPostPublicationLifecycle(t *testing.T) {
	p := newPost(t)
	if p.IsPublished() || p.PublishedAt() != nil {
		t.Fatal("new post must be a draft")
	}
	if err := p.Publish(time.Now()); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if !p.IsPublished() || p.PublishedAt() == nil {
		t.Fatal("publish did not set state")
	}
	firstPublished := *p.PublishedAt()
	time.Sleep(time.Millisecond)
	if err := p.Publish(time.Now()); err != nil {
		t.Fatalf("re-publish: %v", err)
	}
	if !p.PublishedAt().Equal(firstPublished) {
		t.Fatal("publication timestamp changed on re-publish")
	}
	p.Unpublish(time.Now())
	if p.IsPublished() || p.PublishedAt() != nil {
		t.Fatal("unpublish did not clear state")
	}
}

func TestReconstitutePostRejectsInconsistentTimestamps(t *testing.T) {
	p := newPost(t)
	_, err := entities.ReconstitutePost(
		p.ID(), p.AuthorID(), p.Title(), p.Slug(), p.Excerpt(), p.Content(),
		p.Cover(), valueobjects.StatusPublished, nil, p.CreatedAt(), p.UpdatedAt(), nil,
	)
	if !errors.Is(err, domainerrors.ErrInvalid) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestPostTagsAreCopiedAndDeduplicated(t *testing.T) {
	p := newPost(t)
	id := valueobjects.NewTagID()
	p.SetTags([]valueobjects.TagID{id, id, {}})
	tags := p.Tags()
	if len(tags) != 1 || !tags[0].Equal(id) {
		t.Fatalf("unexpected tags: %+v", tags)
	}
	tags[0] = valueobjects.NewTagID()
	if p.Tags()[0].Equal(tags[0]) {
		t.Fatal("Tags() returned internal slice")
	}
}

func TestCommentModeration(t *testing.T) {
	author, err := valueobjects.NewCommentAuthorName("Maria")
	if err != nil {
		t.Fatal(err)
	}
	body, err := valueobjects.NewCommentBody("Ótimo artigo!")
	if err != nil {
		t.Fatal(err)
	}
	c, err := entities.NewComment(valueobjects.NewCommentID(), valueobjects.NewPostID(), author, body, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if c.Status() != valueobjects.CommentPending || c.IsPublic() {
		t.Fatal("new comment must be pending")
	}
	c.Approve(time.Now())
	if !c.IsPublic() {
		t.Fatal("approved comment must be public")
	}
	c.Reject(time.Now())
	if c.IsPublic() {
		t.Fatal("rejected comment must not be public")
	}
}

func TestUserPasswordChange(t *testing.T) {
	username := valueobjects.MustUsername("root")
	u, err := entities.NewUser(valueobjects.NewUserID(), username, "hash-1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := u.ChangePassword("", time.Now()); err == nil {
		t.Fatal("empty hash accepted")
	}
	if err := u.ChangePassword("hash-2", time.Now()); err != nil {
		t.Fatal(err)
	}
	if u.PasswordHash() != "hash-2" {
		t.Fatal("password hash not changed")
	}
}

func TestSessionExpiry(t *testing.T) {
	now := time.Now()
	s, err := entities.NewSession("token", valueobjects.NewUserID(), now, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if s.IsExpired(now) || !s.IsExpired(now.Add(2*time.Hour)) {
		t.Fatal("expiry rule failed")
	}
}
