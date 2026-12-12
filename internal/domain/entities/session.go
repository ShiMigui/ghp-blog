package entities

import (
	"time"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// Session is a server-side authentication session. The opaque identifier is
// the only value stored in the visitor's cookie.
type Session struct {
	id        string
	userID    valueobjects.UserID
	createdAt time.Time
	expiresAt time.Time
}

func NewSession(id string, userID valueobjects.UserID, now time.Time, ttl time.Duration) (*Session, error) {
	if id == "" || userID.IsZero() || ttl <= 0 {
		return nil, domainerrors.NewValidationError("session", "is invalid")
	}
	return &Session{
		id:        id,
		userID:    userID,
		createdAt: now,
		expiresAt: now.Add(ttl),
	}, nil
}

func ReconstituteSession(id string, userID valueobjects.UserID, createdAt, expiresAt time.Time) (*Session, error) {
	if id == "" || userID.IsZero() || !expiresAt.After(createdAt) {
		return nil, domainerrors.NewValidationError("session", "is invalid")
	}
	return &Session{id: id, userID: userID, createdAt: createdAt, expiresAt: expiresAt}, nil
}

func (s *Session) ID() string                  { return s.id }
func (s *Session) UserID() valueobjects.UserID { return s.userID }
func (s *Session) CreatedAt() time.Time        { return s.createdAt }
func (s *Session) ExpiresAt() time.Time        { return s.expiresAt }

func (s *Session) IsExpired(now time.Time) bool { return !now.Before(s.expiresAt) }
