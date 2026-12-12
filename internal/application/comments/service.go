// Package comments implements public submission and moderation use cases.
package comments

import (
	"context"
	"strings"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type Service struct {
	comments repositories.CommentRepository
	posts    repositories.PostRepository
	now      func() time.Time
}

func NewService(comments repositories.CommentRepository, posts repositories.PostRepository, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{comments: comments, posts: posts, now: now}
}

// Create stores a pending comment. Comments are accepted only on published
// posts. Both text fields are validated by Value Objects; the body remains
// plain text and is rendered escaped.
func (s *Service) Create(ctx context.Context, postSlug, author, body string) (*entities.Comment, error) {
	slug, err := valueobjects.NewPostSlug(strings.TrimSpace(postSlug))
	if err != nil {
		return nil, domainerrors.ErrNotFound
	}
	post, err := s.posts.FindPublishedBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}
	name, err := valueobjects.NewCommentAuthorName(author)
	if err != nil {
		return nil, err
	}
	text, err := valueobjects.NewCommentBody(body)
	if err != nil {
		return nil, err
	}
	comment, err := entities.NewComment(valueobjects.NewCommentID(), post.ID(), name, text, s.now())
	if err != nil {
		return nil, err
	}
	if err := s.comments.Save(ctx, comment); err != nil {
		return nil, err
	}
	return comment, nil
}

func (s *Service) ListApproved(ctx context.Context, postID valueobjects.PostID, page valueobjects.Pagination) ([]entities.Comment, error) {
	return s.comments.ListApprovedByPost(ctx, postID, page)
}

func (s *Service) ListPending(ctx context.Context, page valueobjects.Pagination) ([]entities.Comment, error) {
	return s.comments.ListPending(ctx, page)
}

func (s *Service) CountPending(ctx context.Context) (int, error) {
	return s.comments.CountPending(ctx)
}

// Moderate applies a moderation action: approve, reject or pending.
func (s *Service) Moderate(ctx context.Context, id valueobjects.CommentID, action string) error {
	comment, err := s.comments.FindByID(ctx, id)
	if err != nil {
		return err
	}
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "approve":
		comment.Approve(s.now())
	case "reject":
		comment.Reject(s.now())
	case "pending":
		comment.MarkPending(s.now())
	default:
		return domainerrors.NewValidationError("action", "must be approve, reject or pending")
	}
	return s.comments.Save(ctx, comment)
}

func (s *Service) Delete(ctx context.Context, id valueobjects.CommentID) error {
	return s.comments.Delete(ctx, id)
}

// ParseCommentID is used by moderation routes.
func ParseCommentID(raw string) (valueobjects.CommentID, error) {
	return valueobjects.ParseCommentID(raw)
}
