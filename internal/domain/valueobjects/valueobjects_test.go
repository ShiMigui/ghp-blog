package valueobjects_test

import (
	"testing"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

func TestIDs(t *testing.T) {
	a, b := valueobjects.NewPostID(), valueobjects.NewPostID()
	if a.IsZero() || b.IsZero() || a.Equal(b) {
		t.Fatalf("expected two distinct non-zero post ids, got %q and %q", a, b)
	}
	parsed, err := valueobjects.ParsePostID(a.String())
	if err != nil || !parsed.Equal(a) {
		t.Fatalf("round trip failed: %v, %q", err, parsed)
	}
	for _, bad := range []string{"", "not-a-uuid", "00000000-0000-0000-0000-000000000000"} {
		if _, err := valueobjects.ParsePostID(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestUsername(t *testing.T) {
	for _, raw := range []string{" root ", "ROOT", "root_2"} {
		u, err := valueobjects.NewUsername(raw)
		if err != nil {
			t.Fatalf("NewUsername(%q): %v", raw, err)
		}
		if u.String() != "root" && u.String() != "root_2" {
			t.Fatalf("unexpected normalization: %q", u.String())
		}
	}
	for _, bad := range []string{"ab", "has space", "123", "a!", ""} {
		if _, err := valueobjects.NewUsername(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestSlugs(t *testing.T) {
	for _, raw := range []string{"hello-world", "ghp-101", "123"} {
		if _, err := valueobjects.NewPostSlug(raw); err != nil {
			t.Fatalf("NewPostSlug(%q): %v", raw, err)
		}
	}
	if normalized, err := valueobjects.NewPostSlug("Upper"); err != nil || normalized.String() != "upper" {
		t.Fatalf("slug should be normalized to lowercase: %q, %v", normalized, err)
	}
	for _, bad := range []string{"", "two--dashes", "trailing-", "a b", "açú"} {
		if _, err := valueobjects.NewPostSlug(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
	if got := valueobjects.Slugify("Introdução ao GHP — Parte 1!"); got != "introducao-ao-ghp-parte-1" {
		t.Fatalf("Slugify: got %q", got)
	}
}

func TestTextLimits(t *testing.T) {
	if _, err := valueobjects.NewPostTitle("  "); err == nil {
		t.Fatal("empty title accepted")
	}
	if _, err := valueobjects.NewExcerpt("x"); err != nil {
		t.Fatalf("excerpt: %v", err)
	}
	if _, err := valueobjects.NewMarkdownContent("# Hello"); err != nil {
		t.Fatalf("markdown: %v", err)
	}
	if _, err := valueobjects.NewCommentBody("<script>alert(1)</script>"); err != nil {
		t.Fatalf("comment body should allow plain text containing angle brackets: %v", err)
	}
	if _, err := valueobjects.NewCommentBody(""); err == nil {
		t.Fatal("empty comment accepted")
	}
}

func TestStatuses(t *testing.T) {
	if s, err := valueobjects.ParsePublicationStatus("published"); err != nil || !s.IsPublished() {
		t.Fatalf("published status: %v %v", s, err)
	}
	if _, err := valueobjects.ParsePublicationStatus("ARCHIVED"); err == nil {
		t.Fatal("invalid status accepted")
	}
	if _, err := valueobjects.ParseCommentStatus("approved"); err != nil {
		t.Fatalf("comment status: %v", err)
	}
}

func TestImageReference(t *testing.T) {
	for _, good := range []string{"", "/uploads/cover-123.webp", "/cover.png"} {
		if _, err := valueobjects.NewImageReference(good); err != nil {
			t.Fatalf("NewImageReference(%q): %v", good, err)
		}
	}
	for _, bad := range []string{"../secret", "/uploads/../x.png", "http://evil/x.png", "/a b.png"} {
		if _, err := valueobjects.NewImageReference(bad); err == nil {
			t.Fatalf("expected %q to be rejected", bad)
		}
	}
}

func TestPagination(t *testing.T) {
	p, err := valueobjects.NewPagination(0, 0)
	if err != nil || p.Page != 1 || p.PageSize != 10 {
		t.Fatalf("defaults failed: %+v %v", p, err)
	}
	if _, err := valueobjects.NewPagination(1, 51); !domainerrors.IsValidation(err) {
		t.Fatalf("expected validation error: %v", err)
	}
}
