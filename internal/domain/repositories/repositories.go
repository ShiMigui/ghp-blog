// Package repositories declares the persistence contracts required by the
// application. Implementations live in infrastructure; no vendor-specific
// type appears here.
package repositories

import (
	"context"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type UserRepository interface {
	Save(ctx context.Context, user *entities.User) error
	FindByID(ctx context.Context, id valueobjects.UserID) (*entities.User, error)
	FindByUsername(ctx context.Context, username valueobjects.Username) (*entities.User, error)
}

type PostRepository interface {
	// Save inserts or updates a post together with its tag assignments in a
	// single transaction.
	Save(ctx context.Context, post *entities.Post) error
	FindByID(ctx context.Context, id valueobjects.PostID) (*entities.Post, error)
	FindBySlug(ctx context.Context, slug valueobjects.PostSlug) (*entities.Post, error)
	FindPublishedBySlug(ctx context.Context, slug valueobjects.PostSlug) (*entities.Post, error)
	ListPublished(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error)
	ListAll(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error)
	ListPublishedByTagSlug(ctx context.Context, slug valueobjects.TagSlug, page valueobjects.Pagination) ([]entities.Post, error)
	ListPublishedRelated(ctx context.Context, id valueobjects.PostID, limit int) ([]entities.Post, error)
	ExistsBySlug(ctx context.Context, slug valueobjects.PostSlug) (bool, error)
	Delete(ctx context.Context, id valueobjects.PostID) error
}

type TagRepository interface {
	Save(ctx context.Context, tag *entities.Tag) error
	FindByID(ctx context.Context, id valueobjects.TagID) (*entities.Tag, error)
	FindBySlug(ctx context.Context, slug valueobjects.TagSlug) (*entities.Tag, error)
	FindByIDs(ctx context.Context, ids []valueobjects.TagID) ([]entities.Tag, error)
	ListAll(ctx context.Context) ([]entities.Tag, error)
	Delete(ctx context.Context, id valueobjects.TagID) error
}

type CommentRepository interface {
	Save(ctx context.Context, comment *entities.Comment) error
	FindByID(ctx context.Context, id valueobjects.CommentID) (*entities.Comment, error)
	ListApprovedByPost(ctx context.Context, postID valueobjects.PostID, page valueobjects.Pagination) ([]entities.Comment, error)
	ListPending(ctx context.Context, page valueobjects.Pagination) ([]entities.Comment, error)
	CountPending(ctx context.Context) (int, error)
	Delete(ctx context.Context, id valueobjects.CommentID) error
}

type SessionRepository interface {
	Save(ctx context.Context, session *entities.Session) error
	FindByID(ctx context.Context, id string) (*entities.Session, error)
	DeleteByID(ctx context.Context, id string) error
	DeleteByUserID(ctx context.Context, id valueobjects.UserID) error
	DeleteExpired(ctx context.Context, now time.Time) error
}
