// Package publishing implements post, tag and publication use cases.
package publishing

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type Service struct {
	posts repositories.PostRepository
	tags  repositories.TagRepository
	now   func() time.Time
}

func NewService(posts repositories.PostRepository, tags repositories.TagRepository, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{posts: posts, tags: tags, now: now}
}

// PostInput carries editable post fields. Values are validated by Value
// Objects inside NewPost/UpdatePost.
type PostInput struct {
	Title     string
	Slug      string
	Excerpt   string
	Content   string
	Cover     string
	TagNames  []string
	Published bool
}

type TagInput struct {
	Name string
	Slug string
}

func (s *Service) CreatePost(ctx context.Context, authorID valueobjects.UserID, in PostInput) (*entities.Post, error) {
	title, err := valueobjects.NewPostTitle(in.Title)
	if err != nil {
		return nil, err
	}
	slugValue := strings.TrimSpace(in.Slug)
	if slugValue == "" {
		slugValue = valueobjects.Slugify(in.Title)
	}
	slug, err := valueobjects.NewPostSlug(slugValue)
	if err != nil {
		return nil, err
	}
	slug, err = s.uniqueSlug(ctx, slug, valueobjects.PostID{})
	if err != nil {
		return nil, err
	}
	excerpt, err := valueobjects.NewExcerpt(in.Excerpt)
	if err != nil {
		return nil, err
	}
	content, err := valueobjects.NewMarkdownContent(in.Content)
	if err != nil {
		return nil, err
	}
	cover, err := valueobjects.NewImageReference(in.Cover)
	if err != nil {
		return nil, err
	}
	post, err := entities.NewPost(valueobjects.NewPostID(), authorID, title, slug, excerpt, content, cover, s.now())
	if err != nil {
		return nil, err
	}
	tagIDs, err := s.EnsureTags(ctx, in.TagNames)
	if err != nil {
		return nil, err
	}
	post.SetTags(tagIDs)
	if in.Published {
		if err := post.Publish(s.now()); err != nil {
			return nil, err
		}
	}
	if err := s.posts.Save(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *Service) UpdatePost(ctx context.Context, id valueobjects.PostID, in PostInput) (*entities.Post, error) {
	post, err := s.posts.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	title, err := valueobjects.NewPostTitle(in.Title)
	if err != nil {
		return nil, err
	}
	slugValue := strings.TrimSpace(in.Slug)
	if slugValue == "" {
		slugValue = valueobjects.Slugify(in.Title)
	}
	slug, err := valueobjects.NewPostSlug(slugValue)
	if err != nil {
		return nil, err
	}
	slug, err = s.uniqueSlug(ctx, slug, id)
	if err != nil {
		return nil, err
	}
	excerpt, err := valueobjects.NewExcerpt(in.Excerpt)
	if err != nil {
		return nil, err
	}
	content, err := valueobjects.NewMarkdownContent(in.Content)
	if err != nil {
		return nil, err
	}
	cover, err := valueobjects.NewImageReference(in.Cover)
	if err != nil {
		return nil, err
	}
	if err := post.Update(title, slug, excerpt, content, cover, s.now()); err != nil {
		return nil, err
	}
	tagIDs, err := s.EnsureTags(ctx, in.TagNames)
	if err != nil {
		return nil, err
	}
	post.SetTags(tagIDs)
	if in.Published && !post.IsPublished() {
		if err := post.Publish(s.now()); err != nil {
			return nil, err
		}
	}
	if err := s.posts.Save(ctx, post); err != nil {
		return nil, err
	}
	return post, nil
}

func (s *Service) PublishPost(ctx context.Context, id valueobjects.PostID) error {
	post, err := s.posts.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if err := post.Publish(s.now()); err != nil {
		return err
	}
	return s.posts.Save(ctx, post)
}

func (s *Service) UnpublishPost(ctx context.Context, id valueobjects.PostID) error {
	post, err := s.posts.FindByID(ctx, id)
	if err != nil {
		return err
	}
	post.Unpublish(s.now())
	return s.posts.Save(ctx, post)
}

func (s *Service) DeletePost(ctx context.Context, id valueobjects.PostID) error {
	return s.posts.Delete(ctx, id)
}

// SavePost persists an already-mutated aggregate. It is used when a page
// changes only the cover reference, without editing the post fields.
func (s *Service) SavePost(ctx context.Context, post *entities.Post) error {
	return s.posts.Save(ctx, post)
}

func (s *Service) ListPublished(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error) {
	return s.posts.ListPublished(ctx, page)
}

func (s *Service) ListAll(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error) {
	return s.posts.ListAll(ctx, page)
}

func (s *Service) GetPublishedBySlug(ctx context.Context, slug valueobjects.PostSlug) (*entities.Post, error) {
	return s.posts.FindPublishedBySlug(ctx, slug)
}

func (s *Service) GetByID(ctx context.Context, id valueobjects.PostID) (*entities.Post, error) {
	return s.posts.FindByID(ctx, id)
}

func (s *Service) ListPublishedByTag(ctx context.Context, slug valueobjects.TagSlug, page valueobjects.Pagination) ([]entities.Post, error) {
	return s.posts.ListPublishedByTagSlug(ctx, slug, page)
}

func (s *Service) Related(ctx context.Context, id valueobjects.PostID, limit int) ([]entities.Post, error) {
	return s.posts.ListPublishedRelated(ctx, id, limit)
}

// EnsureTags finds or creates tags from display names. Duplicate names in the
// input are ignored.
func (s *Service) EnsureTags(ctx context.Context, names []string) ([]valueobjects.TagID, error) {
	ids := make([]valueobjects.TagID, 0, len(names))
	seen := make(map[string]bool, len(names))
	for _, raw := range names {
		nameValue, err := valueobjects.NewTagName(raw)
		if err != nil {
			return nil, err
		}
		slugValue := valueobjects.Slugify(nameValue.String())
		slug, err := valueobjects.NewTagSlug(slugValue)
		if err != nil {
			return nil, err
		}
		if seen[slug.String()] {
			continue
		}
		seen[slug.String()] = true
		tag, err := s.tags.FindBySlug(ctx, slug)
		if errors.Is(err, domainerrors.ErrNotFound) {
			tag, err = entities.NewTag(valueobjects.NewTagID(), nameValue, slug, s.now())
			if err != nil {
				return nil, err
			}
			if err := s.tags.Save(ctx, tag); err != nil {
				return nil, err
			}
		} else if err != nil {
			return nil, err
		}
		ids = append(ids, tag.ID())
	}
	return ids, nil
}

func (s *Service) ListTags(ctx context.Context) ([]entities.Tag, error) {
	return s.tags.ListAll(ctx)
}

// GetTagBySlug resolves a tag for public tag pages.
func (s *Service) GetTagBySlug(ctx context.Context, slug valueobjects.TagSlug) (*entities.Tag, error) {
	return s.tags.FindBySlug(ctx, slug)
}

func (s *Service) CreateTag(ctx context.Context, in TagInput) (*entities.Tag, error) {
	name, err := valueobjects.NewTagName(in.Name)
	if err != nil {
		return nil, err
	}
	slugValue := strings.TrimSpace(in.Slug)
	if slugValue == "" {
		slugValue = valueobjects.Slugify(in.Name)
	}
	slug, err := valueobjects.NewTagSlug(slugValue)
	if err != nil {
		return nil, err
	}
	existing, err := s.tags.FindBySlug(ctx, slug)
	if err == nil && existing != nil {
		return nil, domainerrors.ErrConflict
	}
	if !errors.Is(err, domainerrors.ErrNotFound) {
		return nil, err
	}
	tag, err := entities.NewTag(valueobjects.NewTagID(), name, slug, s.now())
	if err != nil {
		return nil, err
	}
	if err := s.tags.Save(ctx, tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *Service) DeleteTag(ctx context.Context, id valueobjects.TagID) error {
	return s.tags.Delete(ctx, id)
}

func (s *Service) uniqueSlug(ctx context.Context, slug valueobjects.PostSlug, current valueobjects.PostID) (valueobjects.PostSlug, error) {
	exists, err := s.posts.ExistsBySlug(ctx, slug)
	if err != nil {
		return valueobjects.PostSlug{}, err
	}
	if !exists {
		return slug, nil
	}
	for i := 2; i < 1000; i++ {
		candidate, err := valueobjects.NewPostSlug(fmt.Sprintf("%s-%d", slug.String(), i))
		if err != nil {
			return valueobjects.PostSlug{}, err
		}
		exists, err := s.posts.ExistsBySlug(ctx, candidate)
		if err != nil {
			return valueobjects.PostSlug{}, err
		}
		if !exists {
			return candidate, nil
		}
	}
	return valueobjects.PostSlug{}, domainerrors.NewValidationError("slug", "could not generate a unique slug")
}
