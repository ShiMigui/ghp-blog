package media_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ShiMigui/ghp-blog/internal/infrastructure/media"
)

func TestValidatorChecksActualContent(t *testing.T) {
	validator := media.Validator{}
	cases := map[string][]byte{
		"png":  {0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0},
		"jpg":  {0xff, 0xd8, 0xff, 0xe0, 0, 0, 0, 0, 0, 0, 0, 0},
		"webp": append([]byte("RIFF"), append([]byte{0, 0, 0, 0}, []byte("WEBP")...)...),
	}
	for want, data := range cases {
		got, err := validator.Validate(data)
		if err != nil || got != want {
			t.Fatalf("%s: got %q, %v", want, got, err)
		}
	}
	fakes := [][]byte{
		[]byte("not an image at all"),
		append([]byte("RIFF"), []byte("XXXX0000")...),
		{0x89, 'P', 'N'},
	}
	for _, data := range fakes {
		if _, err := validator.Validate(data); err == nil {
			t.Fatalf("accepted invalid content: %q", data)
		}
	}
}

func TestLocalStorageSafePaths(t *testing.T) {
	root := t.TempDir()
	storage, err := media.NewLocalStorage(root)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	data := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0, 0, 0, 0}
	reference, err := storage.Put(ctx, data, "png")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(reference, "/uploads/") || strings.Contains(reference, "..") {
		t.Fatalf("unsafe reference: %q", reference)
	}
	name := strings.TrimPrefix(reference, "/uploads/")
	if _, err := os.Stat(filepath.Join(root, name)); err != nil {
		t.Fatalf("file not stored: %v", err)
	}
	for _, bad := range []string{"../../etc/passwd", "/etc/passwd", "/uploads/../x.png", "/uploads/a/b.png"} {
		if err := storage.Delete(ctx, bad); err == nil {
			t.Fatalf("unsafe reference accepted: %q", bad)
		}
	}
	if err := storage.Delete(ctx, reference); err != nil {
		t.Fatalf("delete failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, name)); !os.IsNotExist(err) {
		t.Fatalf("file not removed: %v", err)
	}
	if _, err := storage.Put(ctx, data, "exe"); err == nil {
		t.Fatal("disallowed extension accepted")
	}
}
