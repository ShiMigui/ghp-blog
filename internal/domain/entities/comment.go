package entities

import (
	"time"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// Comment is an independent aggregate that references a Post by ID. Its body
// is plain text; HTML and Markdown are never interpreted here or in the UI.
type Comment struct {
	id         valueobjects.CommentID
	postID     valueobjects.PostID
	authorName valueobjects.CommentAuthorName
	body       valueobjects.CommentBody
	status     valueobjects.CommentStatus
	createdAt  time.Time
	updatedAt  time.Time
}

func NewComment(
	id valueobjects.CommentID,
	postID valueobjects.PostID,
	authorName valueobjects.CommentAuthorName,
	body valueobjects.CommentBody,
	now time.Time,
) (*Comment, error) {
	if id.IsZero() || postID.IsZero() {
		return nil, domainerrors.NewValidationError("id", "is required")
	}
	return &Comment{
		id:         id,
		postID:     postID,
		authorName: authorName,
		body:       body,
		status:     valueobjects.CommentPending,
		createdAt:  now,
		updatedAt:  now,
	}, nil
}

func ReconstituteComment(
	id valueobjects.CommentID,
	postID valueobjects.PostID,
	authorName valueobjects.CommentAuthorName,
	body valueobjects.CommentBody,
	status valueobjects.CommentStatus,
	createdAt, updatedAt time.Time,
) (*Comment, error) {
	c, err := NewComment(id, postID, authorName, body, createdAt)
	if err != nil {
		return nil, err
	}
	if status != valueobjects.CommentPending &&
		status != valueobjects.CommentApproved &&
		status != valueobjects.CommentRejected {
		return nil, domainerrors.NewValidationError("status", "must be PENDING, APPROVED or REJECTED")
	}
	c.status = status
	c.updatedAt = updatedAt
	return c, nil
}

func (c *Comment) ID() valueobjects.CommentID                 { return c.id }
func (c *Comment) PostID() valueobjects.PostID                { return c.postID }
func (c *Comment) AuthorName() valueobjects.CommentAuthorName { return c.authorName }
func (c *Comment) Body() valueobjects.CommentBody             { return c.body }
func (c *Comment) Status() valueobjects.CommentStatus         { return c.status }
func (c *Comment) CreatedAt() time.Time                       { return c.createdAt }
func (c *Comment) UpdatedAt() time.Time                       { return c.updatedAt }

func (c *Comment) IsPublic() bool { return c.status.IsApproved() }

func (c *Comment) Approve(now time.Time) {
	c.status = valueobjects.CommentApproved
	c.updatedAt = now
}

func (c *Comment) Reject(now time.Time) {
	c.status = valueobjects.CommentRejected
	c.updatedAt = now
}

func (c *Comment) MarkPending(now time.Time) {
	c.status = valueobjects.CommentPending
	c.updatedAt = now
}
