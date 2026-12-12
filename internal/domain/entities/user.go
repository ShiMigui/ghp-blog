// Package entities contains aggregates that enforce their own invariants.
package entities

import (
	"strings"
	"time"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// User is an administrator account. The password hash is opaque to the
// domain: hashing and verification belong to infrastructure/security.
type User struct {
	id           valueobjects.UserID
	username     valueobjects.Username
	passwordHash string
	createdAt    time.Time
	updatedAt    time.Time
}

func NewUser(
	id valueobjects.UserID,
	username valueobjects.Username,
	passwordHash string,
	now time.Time,
) (*User, error) {
	hash := strings.TrimSpace(passwordHash)
	if hash == "" {
		return nil, domainerrors.NewValidationError("password_hash", "is required")
	}
	return &User{
		id:           id,
		username:     username,
		passwordHash: hash,
		createdAt:    now,
		updatedAt:    now,
	}, nil
}

// ReconstituteUser rebuilds a persisted user, preserving stored timestamps.
func ReconstituteUser(
	id valueobjects.UserID,
	username valueobjects.Username,
	passwordHash string,
	createdAt, updatedAt time.Time,
) (*User, error) {
	u, err := NewUser(id, username, passwordHash, createdAt)
	if err != nil {
		return nil, err
	}
	u.updatedAt = updatedAt
	return u, nil
}

func (u *User) ID() valueobjects.UserID         { return u.id }
func (u *User) Username() valueobjects.Username { return u.username }
func (u *User) PasswordHash() string            { return u.passwordHash }
func (u *User) CreatedAt() time.Time            { return u.createdAt }
func (u *User) UpdatedAt() time.Time            { return u.updatedAt }

func (u *User) ChangePassword(passwordHash string, now time.Time) error {
	hash := strings.TrimSpace(passwordHash)
	if hash == "" {
		return domainerrors.NewValidationError("password_hash", "is required")
	}
	u.passwordHash = hash
	u.updatedAt = now
	return nil
}
