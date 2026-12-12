// Package media implements cover-upload use cases without depending on the
// filesystem or on a specific cloud provider.
package media

import (
	"context"
	"errors"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
	"github.com/ShiMigui/ghp-blog/internal/domain/valueobjects"
)

// ContentValidator inspects actual bytes and returns a safe file extension.
type ContentValidator interface {
	Validate(data []byte) (extension string, err error)
}

// Storage persists upload bytes under a generated name and returns the
// browser-facing reference. It must never trust a caller-supplied path.
type Storage interface {
	Put(ctx context.Context, data []byte, extension string) (reference string, err error)
	Delete(ctx context.Context, reference string) error
}

type Service struct {
	validator ContentValidator
	storage   Storage
	maxSize   int64
}

func NewService(validator ContentValidator, storage Storage, maxSize int64) *Service {
	return &Service{validator: validator, storage: storage, maxSize: maxSize}
}

func (s *Service) UploadCover(ctx context.Context, data []byte) (valueobjects.ImageReference, error) {
	if len(data) == 0 {
		return valueobjects.ImageReference{}, domainerrors.NewValidationError("cover", "is empty")
	}
	if int64(len(data)) > s.maxSize {
		return valueobjects.ImageReference{}, domainerrors.NewValidationError("cover", "is too large")
	}
	extension, err := s.validator.Validate(data)
	if err != nil {
		return valueobjects.ImageReference{}, err
	}
	reference, err := s.storage.Put(ctx, data, extension)
	if err != nil {
		return valueobjects.ImageReference{}, err
	}
	return valueobjects.NewImageReference(reference)
}

func (s *Service) DeleteCover(ctx context.Context, reference valueobjects.ImageReference) error {
	if reference.IsEmpty() {
		return nil
	}
	if err := s.storage.Delete(ctx, reference.String()); err != nil && !errors.Is(err, domainerrors.ErrNotFound) {
		return err
	}
	return nil
}
