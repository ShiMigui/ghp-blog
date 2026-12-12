package media_test

import (
	"context"
	"testing"

	"github.com/ShiMigui/ghp-blog/internal/application/fakes"
	"github.com/ShiMigui/ghp-blog/internal/application/media"
	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

func TestUploadCoverValidation(t *testing.T) {
	svc := media.NewService(fakes.Validator{}, fakes.NewStorage(), 8)
	ctx := context.Background()
	if _, err := svc.UploadCover(ctx, nil); err == nil {
		t.Fatal("empty upload accepted")
	}
	if _, err := svc.UploadCover(ctx, []byte("123456789")); err == nil {
		t.Fatal("oversized upload accepted")
	}
	ref, err := svc.UploadCover(ctx, []byte("data"))
	if err != nil {
		t.Fatal(err)
	}
	if ref.IsEmpty() || ref.String() == "" {
		t.Fatal("no reference returned")
	}
}

func TestDeleteEmptyCoverIsNoOp(t *testing.T) {
	svc := media.NewService(fakes.Validator{}, fakes.NewStorage(), 100)
	empty, err := valueobjects.NewImageReference("")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.DeleteCover(context.Background(), empty); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.UploadCover(context.Background(), []byte{}); !domainerrors.IsValidation(err) {
		t.Fatalf("expected validation error: %v", err)
	}
}
