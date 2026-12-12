package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type PostRepository struct {
	db *pgxpool.Pool
}

var _ repositories.PostRepository = (*PostRepository)(nil)

func NewPostRepository(db *pgxpool.Pool) *PostRepository { return &PostRepository{db: db} }

const postColumns = `
	id, author_id, title, slug, excerpt, content_markdown,
	cover_image, status, created_at, updated_at, published_at`

const aliasedPostColumns = `
	p.id, p.author_id, p.title, p.slug, p.excerpt, p.content_markdown,
	p.cover_image, p.status, p.created_at, p.updated_at, p.published_at`

func (r *PostRepository) Save(ctx context.Context, post *entities.Post) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return translate(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `
		INSERT INTO posts (
			id, author_id, title, slug, excerpt, content_markdown,
			cover_image, status, created_at, updated_at, published_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title,
			slug = EXCLUDED.slug,
			excerpt = EXCLUDED.excerpt,
			content_markdown = EXCLUDED.content_markdown,
			cover_image = EXCLUDED.cover_image,
			status = EXCLUDED.status,
			updated_at = EXCLUDED.updated_at,
			published_at = EXCLUDED.published_at`,
		post.ID().String(), post.AuthorID().String(), post.Title().String(),
		post.Slug().String(), post.Excerpt().String(), post.Content().String(),
		nullableString(post.Cover().String()), post.Status().String(),
		post.CreatedAt(), post.UpdatedAt(), nullableTime(post.PublishedAt()))
	if err != nil {
		return translate(err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM post_tags WHERE post_id = $1`, post.ID().String()); err != nil {
		return translate(err)
	}
	for _, tagID := range post.Tags() {
		if _, err := tx.Exec(ctx, `
			INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2)
			ON CONFLICT DO NOTHING`, post.ID().String(), tagID.String()); err != nil {
			return translate(err)
		}
	}
	return translate(tx.Commit(ctx))
}

func (r *PostRepository) FindByID(ctx context.Context, id valueobjects.PostID) (*entities.Post, error) {
	row := r.db.QueryRow(ctx, `SELECT `+postColumns+` FROM posts WHERE id = $1`, id.String())
	return scanPost(ctx, r.db, row)
}

func (r *PostRepository) FindBySlug(ctx context.Context, slug valueobjects.PostSlug) (*entities.Post, error) {
	row := r.db.QueryRow(ctx, `SELECT `+postColumns+` FROM posts WHERE slug = $1`, slug.String())
	return scanPost(ctx, r.db, row)
}

func (r *PostRepository) FindPublishedBySlug(ctx context.Context, slug valueobjects.PostSlug) (*entities.Post, error) {
	row := r.db.QueryRow(ctx, `
		SELECT `+postColumns+` FROM posts WHERE slug = $1 AND status = 'PUBLISHED'`, slug.String())
	return scanPost(ctx, r.db, row)
}

func (r *PostRepository) ListPublished(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error) {
	return r.list(ctx, `
		SELECT `+postColumns+` FROM posts
		WHERE status = 'PUBLISHED'
		ORDER BY published_at DESC
		LIMIT $1 OFFSET $2`, page.Limit(), page.Offset())
}

func (r *PostRepository) ListAll(ctx context.Context, page valueobjects.Pagination) ([]entities.Post, error) {
	return r.list(ctx, `
		SELECT `+postColumns+` FROM posts
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`, page.Limit(), page.Offset())
}

func (r *PostRepository) ListPublishedByTagSlug(
	ctx context.Context,
	slug valueobjects.TagSlug,
	page valueobjects.Pagination,
) ([]entities.Post, error) {
	return r.list(ctx, `
		SELECT `+aliasedPostColumns+`
		FROM posts p
		JOIN post_tags pt ON pt.post_id = p.id
		JOIN tags t ON t.id = pt.tag_id
		WHERE t.slug = $1 AND p.status = 'PUBLISHED'
		ORDER BY p.published_at DESC
		LIMIT $2 OFFSET $3`, slug.String(), page.Limit(), page.Offset())
}

func (r *PostRepository) ListPublishedRelated(ctx context.Context, id valueobjects.PostID, limit int) ([]entities.Post, error) {
	if limit < 1 {
		limit = 3
	}
	return r.list(ctx, `
		SELECT `+aliasedPostColumns+`
		FROM posts p
		WHERE p.status = 'PUBLISHED' AND p.id <> $1
		AND EXISTS (
			SELECT 1 FROM post_tags a
			JOIN post_tags b ON b.tag_id = a.tag_id
			WHERE a.post_id = p.id AND b.post_id = $1
		)
		ORDER BY p.published_at DESC
		LIMIT $2`, id.String(), limit)
}

func (r *PostRepository) ExistsBySlug(ctx context.Context, slug valueobjects.PostSlug) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM posts WHERE slug = $1)`, slug.String()).Scan(&exists)
	return exists, translate(err)
}

func (r *PostRepository) Delete(ctx context.Context, id valueobjects.PostID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM posts WHERE id = $1`, id.String())
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}

func (r *PostRepository) list(ctx context.Context, query string, args ...any) ([]entities.Post, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := make([]entities.Post, 0)
	for rows.Next() {
		post, err := scanPost(ctx, r.db, rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *post)
	}
	return out, translate(rows.Err())
}
