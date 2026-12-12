package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type TagRepository struct {
	db *pgxpool.Pool
}

var _ repositories.TagRepository = (*TagRepository)(nil)

func NewTagRepository(db *pgxpool.Pool) *TagRepository { return &TagRepository{db: db} }

func (r *TagRepository) Save(ctx context.Context, tag *entities.Tag) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO tags (id, name, slug, created_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			name = EXCLUDED.name,
			slug = EXCLUDED.slug`,
		tag.ID().String(), tag.Name().String(), tag.Slug().String(), tag.CreatedAt())
	return translate(err)
}

func (r *TagRepository) FindByID(ctx context.Context, id valueobjects.TagID) (*entities.Tag, error) {
	return r.findBy(ctx, "id", id.String())
}

func (r *TagRepository) FindBySlug(ctx context.Context, slug valueobjects.TagSlug) (*entities.Tag, error) {
	return r.findBy(ctx, "slug", slug.String())
}

func (r *TagRepository) findBy(ctx context.Context, column, value string) (*entities.Tag, error) {
	row := r.db.QueryRow(ctx, `
		SELECT id, name, slug, created_at FROM tags WHERE `+column+` = $1`, value)
	return scanTag(row)
}

func (r *TagRepository) FindByIDs(ctx context.Context, ids []valueobjects.TagID) ([]entities.Tag, error) {
	if len(ids) == 0 {
		return []entities.Tag{}, nil
	}
	raw := make([]string, 0, len(ids))
	for _, id := range ids {
		raw = append(raw, id.String())
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, name, slug, created_at FROM tags WHERE id = ANY($1) ORDER BY name`, raw)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := make([]entities.Tag, 0, len(ids))
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *tag)
	}
	return out, translate(rows.Err())
}

func (r *TagRepository) ListAll(ctx context.Context) ([]entities.Tag, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, slug, created_at FROM tags ORDER BY name`)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := make([]entities.Tag, 0)
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *tag)
	}
	return out, translate(rows.Err())
}

func (r *TagRepository) Delete(ctx context.Context, id valueobjects.TagID) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM tags WHERE id = $1`, id.String())
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}
