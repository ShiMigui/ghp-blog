package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

// translate converts driver errors into domain errors so presentation code
// never has to inspect vendor-specific error types.
func translate(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, domainerrors.ErrNotFound) || errors.Is(err, domainerrors.ErrConflict) || errors.Is(err, domainerrors.ErrInvalid) || errors.Is(err, domainerrors.ErrUnauthorized) {
		return err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domainerrors.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			return domainerrors.ErrConflict
		case "23503": // foreign_key_violation
			return domainerrors.ErrNotFound
		case "23502", "23514", "22001": // not_null, check, string_too_long
			return domainerrors.ErrInvalid
		}
	}
	return err
}
