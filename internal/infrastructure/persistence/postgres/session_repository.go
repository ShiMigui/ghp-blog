package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type SessionRepository struct {
	db *pgxpool.Pool
}

var _ repositories.SessionRepository = (*SessionRepository)(nil)

func NewSessionRepository(db *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Save(ctx context.Context, session *entities.Session) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO sessions (id, user_id, created_at, expires_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (id) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			expires_at = EXCLUDED.expires_at`,
		session.ID(), session.UserID().String(), session.CreatedAt(), session.ExpiresAt())
	return translate(err)
}

func (r *SessionRepository) FindByID(ctx context.Context, id string) (*entities.Session, error) {
	var (
		userID               string
		createdAt, expiresAt time.Time
	)
	err := r.db.QueryRow(ctx, `
		SELECT user_id, created_at, expires_at FROM sessions WHERE id = $1`, id).
		Scan(&userID, &createdAt, &expiresAt)
	if err != nil {
		return nil, translate(err)
	}
	uid, err := parseID(userID, valueobjects.ParseUserID)
	if err != nil {
		return nil, err
	}
	return entities.ReconstituteSession(id, uid, createdAt, expiresAt)
}

func (r *SessionRepository) DeleteByID(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE id = $1`, id)
	if err != nil {
		return translate(err)
	}
	if tag.RowsAffected() == 0 {
		return domainerrors.ErrNotFound
	}
	return nil
}

func (r *SessionRepository) DeleteByUserID(ctx context.Context, id valueobjects.UserID) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, id.String())
	return translate(err)
}

func (r *SessionRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := r.db.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= $1`, now)
	return translate(err)
}
