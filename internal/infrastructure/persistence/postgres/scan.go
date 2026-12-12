package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type scanner interface {
	Scan(dest ...any) error
}

func parseID[T any](raw string, parse func(string) (T, error)) (T, error) {
	var zero T
	value, err := parse(raw)
	if err != nil {
		return zero, domainerrors.ErrInvalid
	}
	return value, nil
}

func scanPost(ctx context.Context, q querier, row scanner) (*entities.Post, error) {
	var (
		id, authorID, title, slug, excerpt, content, status string
		cover                                               sql.NullString
		createdAt, updatedAt                                time.Time
		publishedAt                                         *time.Time
	)
	if err := row.Scan(&id, &authorID, &title, &slug, &excerpt, &content, &cover, &status, &createdAt, &updatedAt, &publishedAt); err != nil {
		return nil, translate(err)
	}
	postID, err := parseID(id, valueobjects.ParsePostID)
	if err != nil {
		return nil, err
	}
	userID, err := parseID(authorID, valueobjects.ParseUserID)
	if err != nil {
		return nil, err
	}
	postTitle, err := valueobjects.NewPostTitle(title)
	if err != nil {
		return nil, err
	}
	postSlug, err := valueobjects.NewPostSlug(slug)
	if err != nil {
		return nil, err
	}
	postExcerpt, err := valueobjects.NewExcerpt(excerpt)
	if err != nil {
		return nil, err
	}
	markdown, err := valueobjects.NewMarkdownContent(content)
	if err != nil {
		return nil, err
	}
	image, err := valueobjects.NewImageReference(cover.String)
	if err != nil {
		return nil, err
	}
	publication, err := valueobjects.ParsePublicationStatus(status)
	if err != nil {
		return nil, err
	}
	tags, err := loadPostTags(ctx, q, postID)
	if err != nil {
		return nil, err
	}
	return entities.ReconstitutePost(
		postID, userID, postTitle, postSlug, postExcerpt, markdown, image,
		publication, tags, createdAt, updatedAt, publishedAt,
	)
}

func loadPostTags(ctx context.Context, q querier, postID valueobjects.PostID) ([]valueobjects.TagID, error) {
	rows, err := q.Query(ctx, `SELECT tag_id FROM post_tags WHERE post_id = $1 ORDER BY tag_id`, postID.String())
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	tags := make([]valueobjects.TagID, 0)
	for rows.Next() {
		var raw string
		if err := rows.Scan(&raw); err != nil {
			return nil, translate(err)
		}
		id, err := parseID(raw, valueobjects.ParseTagID)
		if err != nil {
			return nil, err
		}
		tags = append(tags, id)
	}
	return tags, translate(rows.Err())
}

func scanTag(row scanner) (*entities.Tag, error) {
	var id, name, slug string
	var createdAt time.Time
	if err := row.Scan(&id, &name, &slug, &createdAt); err != nil {
		return nil, translate(err)
	}
	tagID, err := parseID(id, valueobjects.ParseTagID)
	if err != nil {
		return nil, err
	}
	tagName, err := valueobjects.NewTagName(name)
	if err != nil {
		return nil, err
	}
	tagSlug, err := valueobjects.NewTagSlug(slug)
	if err != nil {
		return nil, err
	}
	return entities.ReconstituteTag(tagID, tagName, tagSlug, createdAt)
}

func scanComment(row scanner) (*entities.Comment, error) {
	var (
		id, postID, author, content, status string
		createdAt, updatedAt                time.Time
	)
	if err := row.Scan(&id, &postID, &author, &content, &status, &createdAt, &updatedAt); err != nil {
		return nil, translate(err)
	}
	commentID, err := parseID(id, valueobjects.ParseCommentID)
	if err != nil {
		return nil, err
	}
	parentID, err := parseID(postID, valueobjects.ParsePostID)
	if err != nil {
		return nil, err
	}
	name, err := valueobjects.NewCommentAuthorName(author)
	if err != nil {
		return nil, err
	}
	body, err := valueobjects.NewCommentBody(content)
	if err != nil {
		return nil, err
	}
	moderation, err := valueobjects.ParseCommentStatus(status)
	if err != nil {
		return nil, err
	}
	return entities.ReconstituteComment(commentID, parentID, name, body, moderation, createdAt, updatedAt)
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}
	return value
}
