package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type CommentRepository struct {
	db *pgxpool.Pool
}

var _ repositories.CommentRepository = (*CommentRepository)(nil)

func NewCommentRepository(db *pgxpool.Pool) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) Save(ctx context.Context, comment *entities.Comment) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO comments (id, post_id, author_name, content, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (id) DO UPDATE SET
			author_name = EXCLUDED.author_name,
			content = EXCLUDED.content,
			status = EXCLUDED.status,
			updated_at = EXCLUDED.updated_at`,
		comment.ID().String(), comment.PostID().String(), comment.AuthorName().String(),
		comment.Body().String(), comment.Status().String(), comment.CreatedAt(), comment.UpdatedAt())
	return translate(err)
}

func (r *CommentRepository) FindByID(ctx context.Context, id valueobjects.CommentID) (*entities.Comment, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, post_id, author_name, content, status, created_at, updated_at
		FROM comments WHERE id = $1`, id.String())
	return scanComment(row)
}

func (r *CommentRepository) ListApprovedByPost(
	ctx context.Context,
	postID valueobjects.PostID,
	page valueobjects.Pagination,
) ([]entities.Comment, error) {
	return r.list(ctx, `
		SELECT id, post_id, author_name, content, status, created_at, updated_at
		FROM comments
		WHERE post_id = $1 AND status = 'APPROVED'
		ORDER BY created_at ASC
		LIMIT $2 OFFSET $3`, postID.String(), page.Limit(), page.Offset())
}

func (r *CommentRepository) ListPending(ctx context.Context, page valueobjects.Pagination) ([]entities.Comment, error) {
	return r.list(ctx, `
		SELECT id, post_id, author_name, content, status, created_at, updated_at
		FROM comments
		WHERE status = 'PENDING'
		ORDER BY created_at ASC
		LIMIT $1 OFFSET $2`, page.Limit(), page.Offset())
}

func (r *CommentRepository) CountPending(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM comments WHERE status = 'PENDING'`).Scan(&count)
	return count, translate(err)
}

func (r *CommentRepository) Delete(ctx context.Context, id valueobjects.CommentID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM comments WHERE id = $1`, id.String())
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}

func (r *CommentRepository) list(ctx context.Context, query string, args ...any) ([]entities.Comment, error) {
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := make([]entities.Comment, 0)
	for rows.Next() {
		comment, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *comment)
	}
	return out, translate(rows.Err())
}
