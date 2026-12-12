// Package media validates and persists uploaded cover images.
package media

import (
	"bytes"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

var (
	pngSignature  = []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a}
	jpgSignature  = []byte{0xff, 0xd8, 0xff}
	webpSignature = []byte("RIFF")
)

// Validator checks actual file content and returns a safe extension. Client
// MIME headers and filenames are deliberately ignored.
type Validator struct{}

func (Validator) Validate(data []byte) (string, error) {
	if len(data) < 12 {
		return "", domainerrors.NewValidationError("cover", "is not a supported image")
	}
	switch {
	case bytes.HasPrefix(data, pngSignature):
		return "png", nil
	case bytes.HasPrefix(data, jpgSignature):
		return "jpg", nil
	case bytes.HasPrefix(data, webpSignature) && bytes.Equal(data[8:12], []byte("WEBP")):
		return "webp", nil
	default:
		return "", domainerrors.NewValidationError("cover", "is not a JPEG, PNG or WebP image")
	}
}
