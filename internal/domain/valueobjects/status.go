package valueobjects

import domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"

// PublicationStatus is the lifecycle state of a post.
type PublicationStatus string

const (
	StatusDraft     PublicationStatus = "DRAFT"
	StatusPublished PublicationStatus = "PUBLISHED"
)

func ParsePublicationStatus(raw string) (PublicationStatus, error) {
	s := PublicationStatus(stringsUpper(raw))
	if s != StatusDraft && s != StatusPublished {
		return "", domainerrors.NewValidationError("status", "must be DRAFT or PUBLISHED")
	}
	return s, nil
}

func (s PublicationStatus) String() string { return string(s) }

func (s PublicationStatus) IsPublished() bool { return s == StatusPublished }

func stringsUpper(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'a' && c <= 'z' {
			b[i] = c - ('a' - 'A')
		}
	}
	return string(b)
}

// CommentStatus is the moderation state of a comment.
type CommentStatus string

const (
	CommentPending  CommentStatus = "PENDING"
	CommentApproved CommentStatus = "APPROVED"
	CommentRejected CommentStatus = "REJECTED"
)

func ParseCommentStatus(raw string) (CommentStatus, error) {
	s := CommentStatus(stringsUpper(raw))
	if s != CommentPending && s != CommentApproved && s != CommentRejected {
		return "", domainerrors.NewValidationError("status", "must be PENDING, APPROVED or REJECTED")
	}
	return s, nil
}

func (s CommentStatus) String() string { return string(s) }

func (s CommentStatus) IsApproved() bool { return s == CommentApproved }
