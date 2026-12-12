// Package identity implements administrator authentication use cases.
package identity

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/domain/entities"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/repositories"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// PasswordHasher hashes and verifies passwords. Argon2id is implemented in
// infrastructure/security.
type PasswordHasher interface {
	Hash(ctx context.Context, plaintext string) (string, error)
	Verify(ctx context.Context, hash, plaintext string) (bool, error)
}

type Service struct {
	users      repositories.UserRepository
	sessions   repositories.SessionRepository
	hasher     PasswordHasher
	sessionTTL time.Duration
	now        func() time.Time
	dummyHash  string
}

func NewService(
	users repositories.UserRepository,
	sessions repositories.SessionRepository,
	hasher PasswordHasher,
	sessionTTL time.Duration,
	now func() time.Time,
) (*Service, error) {
	if now == nil {
		now = time.Now
	}
	dummy, err := hasher.Hash(context.Background(), "not-a-real-password")
	if err != nil {
		return nil, err
	}
	return &Service{
		users:      users,
		sessions:   sessions,
		hasher:     hasher,
		sessionTTL: sessionTTL,
		now:        now,
		dummyHash:  dummy,
	}, nil
}

// InitializeRootUser creates the bootstrap administrator only when no account
// with that username exists. It never resets an existing password.
func (s *Service) InitializeRootUser(ctx context.Context, name, password string) error {
	username, err := valueobjects.NewUsername(name)
	if err != nil {
		return err
	}
	if password == "" {
		return domainerrors.NewValidationError("password", "is required")
	}
	existing, err := s.users.FindByUsername(ctx, username)
	if err == nil && existing != nil {
		return nil
	}
	if !errors.Is(err, domainerrors.ErrNotFound) {
		return err
	}
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return err
	}
	user, err := entities.NewUser(valueobjects.NewUserID(), username, hash, s.now())
	if err != nil {
		return err
	}
	return s.users.Save(ctx, user)
}

// Authenticate verifies credentials and returns a newly created session ID.
// The same generic error is returned for unknown users and wrong passwords.
func (s *Service) Authenticate(ctx context.Context, name, password string) (string, error) {
	username, err := valueobjects.NewUsername(name)
	if err != nil {
		return "", domainerrors.ErrUnauthorized
	}
	user, err := s.users.FindByUsername(ctx, username)
	if errors.Is(err, domainerrors.ErrNotFound) {
		// Spend comparable work so response timing does not reveal whether
		// the account exists.
		_, _ = s.hasher.Verify(ctx, s.dummyHash, password)
		return "", domainerrors.ErrUnauthorized
	}
	if err != nil {
		return "", err
	}
	valid, err := s.hasher.Verify(ctx, user.PasswordHash(), password)
	if err != nil {
		return "", err
	}
	if !valid {
		return "", domainerrors.ErrUnauthorized
	}
	return s.createSession(ctx, user.ID())
}

func (s *Service) createSession(ctx context.Context, userID valueobjects.UserID) (string, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	id := hex.EncodeToString(raw[:])
	session, err := entities.NewSession(id, userID, s.now(), s.sessionTTL)
	if err != nil {
		return "", err
	}
	if err := s.sessions.Save(ctx, session); err != nil {
		return "", err
	}
	return id, nil
}

// UserFromSession resolves an authenticated user from a session identifier.
func (s *Service) UserFromSession(ctx context.Context, sessionID string) (*entities.User, error) {
	if sessionID == "" {
		return nil, domainerrors.ErrUnauthorized
	}
	session, err := s.sessions.FindByID(ctx, sessionID)
	if errors.Is(err, domainerrors.ErrNotFound) {
		return nil, domainerrors.ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	if session.IsExpired(s.now()) {
		_ = s.sessions.DeleteByID(ctx, sessionID)
		return nil, domainerrors.ErrUnauthorized
	}
	return s.users.FindByID(ctx, session.UserID())
}

// Logout invalidates a session. It is idempotent for unknown identifiers.
func (s *Service) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	if err := s.sessions.DeleteByID(ctx, sessionID); err != nil && !errors.Is(err, domainerrors.ErrNotFound) {
		return err
	}
	return nil
}
