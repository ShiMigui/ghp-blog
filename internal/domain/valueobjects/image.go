package valueobjects

import (
	"regexp"
	"strings"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

var imageReferencePattern = regexp.MustCompile(`^/(?:[A-Za-z0-9._-]+/)*[A-Za-z0-9._-]+$`)

// ImageReference is a relative, browser-facing reference to a stored upload.
// It never contains user-supplied paths and is validated again on storage.
type ImageReference struct {
	value string
}

func NewImageReference(raw string) (ImageReference, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ImageReference{}, nil
	}
	if !imageReferencePattern.MatchString(value) || strings.Contains(value, "..") {
		return ImageReference{}, domainerrors.NewValidationError("cover_image", "must be a safe upload reference")
	}
	return ImageReference{value: value}, nil
}

func (r ImageReference) String() string { return r.value }

func (r ImageReference) IsEmpty() bool { return r.value == "" }

func (r ImageReference) Equal(other ImageReference) bool { return r.value == other.value }
