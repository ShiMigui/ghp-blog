package entities

import (
	"time"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// Tag is an independent aggregate referenced by posts through IDs.
type Tag struct {
	id        valueobjects.TagID
	name      valueobjects.TagName
	slug      valueobjects.TagSlug
	createdAt time.Time
}

func NewTag(
	id valueobjects.TagID,
	name valueobjects.TagName,
	slug valueobjects.TagSlug,
	now time.Time,
) (*Tag, error) {
	if id.IsZero() {
		return nil, domainerrors.NewValidationError("tag_id", "is required")
	}
	return &Tag{id: id, name: name, slug: slug, createdAt: now}, nil
}

func ReconstituteTag(
	id valueobjects.TagID,
	name valueobjects.TagName,
	slug valueobjects.TagSlug,
	createdAt time.Time,
) (*Tag, error) {
	return NewTag(id, name, slug, createdAt)
}

func (t *Tag) ID() valueobjects.TagID     { return t.id }
func (t *Tag) Name() valueobjects.TagName { return t.name }
func (t *Tag) Slug() valueobjects.TagSlug { return t.slug }
func (t *Tag) CreatedAt() time.Time       { return t.createdAt }
