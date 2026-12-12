package identity_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ShiMigui/ghp-blog/internal/application/fakes"
	"github.com/ShiMigui/ghp-blog/internal/application/identity"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

func mustUsername(t *testing.T, raw string) valueobjects.Username {
	t.Helper()
	value, err := valueobjects.NewUsername(raw)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func newService(t *testing.T) (*identity.Service, *fakes.UserRepository, *fakes.SessionRepository) {
	t.Helper()
	users, sessions := fakes.NewUserRepository(), fakes.NewSessionRepository()
	svc, err := identity.NewService(users, sessions, fakes.Hasher{}, time.Hour, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	return svc, users, sessions
}

func TestInitializeRootIsIdempotent(t *testing.T) {
	svc, users, _ := newService(t)
	ctx := context.Background()
	if err := svc.InitializeRootUser(ctx, "root", "secret"); err != nil {
		t.Fatal(err)
	}
	first, err := users.FindByUsername(ctx, mustUsername(t, "root"))
	if err != nil {
		t.Fatal(err)
	}
	hash := first.PasswordHash()
	if err := svc.InitializeRootUser(ctx, "root", "different-secret"); err != nil {
		t.Fatal(err)
	}
	second, err := users.FindByUsername(ctx, mustUsername(t, "root"))
	if err != nil {
		t.Fatal(err)
	}
	if !first.ID().Equal(second.ID()) || second.PasswordHash() != hash {
		t.Fatal("root initialization was not idempotent")
	}
}

func TestAuthenticateCreatesRotatedSession(t *testing.T) {
	svc, _, sessions := newService(t)
	ctx := context.Background()
	if err := svc.InitializeRootUser(ctx, "root", "secret"); err != nil {
		t.Fatal(err)
	}
	first, err := svc.Authenticate(ctx, "root", "secret")
	if err != nil || first == "" {
		t.Fatalf("authenticate: %q %v", first, err)
	}
	second, err := svc.Authenticate(ctx, "root", "secret")
	if err != nil || second == "" || second == first {
		t.Fatalf("session id was not rotated: %q %q %v", first, second, err)
	}
	if _, err := sessions.FindByID(ctx, first); err != nil {
		t.Fatal("previous session should still exist until logout")
	}
	if err := svc.Logout(ctx, first); err != nil {
		t.Fatal(err)
	}
	if _, err := sessions.FindByID(ctx, first); !errors.Is(err, domainerrors.ErrNotFound) {
		t.Fatalf("session not invalidated: %v", err)
	}
	if _, err := svc.UserFromSession(ctx, first); !errors.Is(err, domainerrors.ErrUnauthorized) {
		t.Fatalf("logged-out session still resolves: %v", err)
	}
}

func TestAuthenticationFailuresAreGeneric(t *testing.T) {
	svc, _, _ := newService(t)
	ctx := context.Background()
	if err := svc.InitializeRootUser(ctx, "root", "secret"); err != nil {
		t.Fatal(err)
	}
	_, unknownErr := svc.Authenticate(ctx, "nobody", "secret")
	_, wrongErr := svc.Authenticate(ctx, "root", "wrong")
	if !errors.Is(unknownErr, domainerrors.ErrUnauthorized) || !errors.Is(wrongErr, domainerrors.ErrUnauthorized) {
		t.Fatalf("expected generic unauthorized errors, got %v and %v", unknownErr, wrongErr)
	}
	if unknownErr.Error() != wrongErr.Error() {
		t.Fatalf("auth errors differ: %q vs %q", unknownErr, wrongErr)
	}
}

func TestExpiredSessionIsRejected(t *testing.T) {
	now := time.Now()
	users, sessions := fakes.NewUserRepository(), fakes.NewSessionRepository()
	svc, err := identity.NewService(users, sessions, fakes.Hasher{}, time.Hour, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := svc.InitializeRootUser(ctx, "root", "secret"); err != nil {
		t.Fatal(err)
	}
	id, err := svc.Authenticate(ctx, "root", "secret")
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	if _, err := svc.UserFromSession(ctx, id); !errors.Is(err, domainerrors.ErrUnauthorized) {
		t.Fatalf("expired session accepted: %v", err)
	}
}
