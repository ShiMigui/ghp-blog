package entities

import (
	"time"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// Post is the publication aggregate. Tag assignments are part of this
// aggregate because they change together with the post.
type Post struct {
	id          valueobjects.PostID
	authorID    valueobjects.UserID
	title       valueobjects.PostTitle
	slug        valueobjects.PostSlug
	excerpt     valueobjects.Excerpt
	content     valueobjects.MarkdownContent
	cover       valueobjects.ImageReference
	status      valueobjects.PublicationStatus
	tags        []valueobjects.TagID
	createdAt   time.Time
	updatedAt   time.Time
	publishedAt *time.Time
}

func NewPost(
	id valueobjects.PostID,
	authorID valueobjects.UserID,
	title valueobjects.PostTitle,
	slug valueobjects.PostSlug,
	excerpt valueobjects.Excerpt,
	content valueobjects.MarkdownContent,
	cover valueobjects.ImageReference,
	now time.Time,
) (*Post, error) {
	if id.IsZero() || authorID.IsZero() {
		return nil, domainerrors.NewValidationError("id", "is required")
	}
	return &Post{
		id:        id,
		authorID:  authorID,
		title:     title,
		slug:      slug,
		excerpt:   excerpt,
		content:   content,
		cover:     cover,
		status:    valueobjects.StatusDraft,
		tags:      []valueobjects.TagID{},
		createdAt: now,
		updatedAt: now,
	}, nil
}

// ReconstitutePost rebuilds a persisted post and verifies that its timestamps
// agree with its publication status.
func ReconstitutePost(
	id valueobjects.PostID,
	authorID valueobjects.UserID,
	title valueobjects.PostTitle,
	slug valueobjects.PostSlug,
	excerpt valueobjects.Excerpt,
	content valueobjects.MarkdownContent,
	cover valueobjects.ImageReference,
	status valueobjects.PublicationStatus,
	tags []valueobjects.TagID,
	createdAt, updatedAt time.Time,
	publishedAt *time.Time,
) (*Post, error) {
	p, err := NewPost(id, authorID, title, slug, excerpt, content, cover, createdAt)
	if err != nil {
		return nil, err
	}
	if status != valueobjects.StatusDraft && status != valueobjects.StatusPublished {
		return nil, domainerrors.NewValidationError("status", "must be DRAFT or PUBLISHED")
	}
	if status.IsPublished() && publishedAt == nil {
		return nil, domainerrors.NewValidationError("published_at", "is required for a published post")
	}
	if !status.IsPublished() && publishedAt != nil {
		return nil, domainerrors.NewValidationError("published_at", "must be empty for a draft")
	}
	p.status = status
	p.updatedAt = updatedAt
	p.publishedAt = publishedAt
	p.SetTags(tags)
	return p, nil
}

func (p *Post) ID() valueobjects.PostID                { return p.id }
func (p *Post) AuthorID() valueobjects.UserID          { return p.authorID }
func (p *Post) Title() valueobjects.PostTitle          { return p.title }
func (p *Post) Slug() valueobjects.PostSlug            { return p.slug }
func (p *Post) Excerpt() valueobjects.Excerpt          { return p.excerpt }
func (p *Post) Content() valueobjects.MarkdownContent  { return p.content }
func (p *Post) Cover() valueobjects.ImageReference     { return p.cover }
func (p *Post) Status() valueobjects.PublicationStatus { return p.status }
func (p *Post) CreatedAt() time.Time                   { return p.createdAt }
func (p *Post) UpdatedAt() time.Time                   { return p.updatedAt }

func (p *Post) PublishedAt() *time.Time {
	if p.publishedAt == nil {
		return nil
	}
	t := *p.publishedAt
	return &t
}

func (p *Post) IsPublished() bool { return p.status.IsPublished() }

// Tags returns a copy so callers cannot mutate aggregate state.
func (p *Post) Tags() []valueobjects.TagID {
	out := make([]valueobjects.TagID, len(p.tags))
	copy(out, p.tags)
	return out
}

func (p *Post) SetTags(ids []valueobjects.TagID) {
	seen := make(map[string]bool, len(ids))
	p.tags = make([]valueobjects.TagID, 0, len(ids))
	for _, id := range ids {
		if id.IsZero() || seen[id.String()] {
			continue
		}
		seen[id.String()] = true
		p.tags = append(p.tags, id)
	}
}

func (p *Post) Update(
	title valueobjects.PostTitle,
	slug valueobjects.PostSlug,
	excerpt valueobjects.Excerpt,
	content valueobjects.MarkdownContent,
	cover valueobjects.ImageReference,
	now time.Time,
) error {
	p.title = title
	p.slug = slug
	p.excerpt = excerpt
	p.content = content
	p.cover = cover
	p.updatedAt = now
	return nil
}

func (p *Post) Publish(now time.Time) error {
	if p.content.String() == "" {
		return domainerrors.NewValidationError("content", "cannot publish an empty post")
	}
	if p.publishedAt == nil {
		t := now
		p.publishedAt = &t
	}
	p.status = valueobjects.StatusPublished
	p.updatedAt = now
	return nil
}

func (p *Post) Unpublish(now time.Time) {
	p.status = valueobjects.StatusDraft
	p.publishedAt = nil
	p.updatedAt = now
}
