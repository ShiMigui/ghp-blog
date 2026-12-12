package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

type UserRepository struct {
	db *pgxpool.Pool
}

var _ repositories.UserRepository = (*UserRepository)(nil)

func NewUserRepository(db *pgxpool.Pool) *UserRepository { return &UserRepository{db: db} }

func (r *UserRepository) Save(ctx context.Context, user *entities.User) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO users (id, username, password_hash, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			username = EXCLUDED.username,
			password_hash = EXCLUDED.password_hash,
			updated_at = EXCLUDED.updated_at`,
		user.ID().String(), user.Username().String(), user.PasswordHash(), user.CreatedAt(), user.UpdatedAt())
	return translate(err)
}

func (r *UserRepository) FindByID(ctx context.Context, id valueobjects.UserID) (*entities.User, error) {
	return r.findBy(ctx, "id", id.String())
}

func (r *UserRepository) FindByUsername(ctx context.Context, username valueobjects.Username) (*entities.User, error) {
	return r.findBy(ctx, "username", username.String())
}

func (r *UserRepository) findBy(ctx context.Context, column, value string) (*entities.User, error) {
	var (
		id, username, hash string
		created, updated   time.Time
	)
	err := r.db.QueryRow(ctx, `
		SELECT id, username, password_hash, created_at, updated_at
		FROM users WHERE `+column+` = $1`, value).
		Scan(&id, &username, &hash, &created, &updated)
	if err != nil {
		return nil, translate(err)
	}
	userID, err := parseID(id, valueobjects.ParseUserID)
	if err != nil {
		return nil, err
	}
	name, err := valueobjects.NewUsername(username)
	if err != nil {
		return nil, err
	}
	user, err := entities.ReconstituteUser(userID, name, hash, created, updated)
	if err != nil {
		return nil, err
	}
	return user, nil
}
