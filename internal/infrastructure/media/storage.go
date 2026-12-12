package media

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"

	domainerrors "github.com/ShiMigui/ghp-blog/internal/domain/errors"
)

const uploadPrefix = "/uploads/"

var allowedExtensions = map[string]bool{"jpg": true, "png": true, "webp": true}

// LocalStorage stores uploads on the local filesystem behind the media
// Storage interface. An S3-compatible adapter can implement the same contract
// without changing application or domain code.
type LocalStorage struct {
	root string
}

func NewLocalStorage(root string) (*LocalStorage, error) {
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(absolute, 0o750); err != nil {
		return nil, err
	}
	return &LocalStorage{root: absolute}, nil
}

func (s *LocalStorage) Put(ctx context.Context, data []byte, extension string) (string, error) {
	if !allowedExtensions[extension] {
		return "", domainerrors.NewValidationError("cover", "has an unsupported extension")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	for attempt := 0; attempt < 5; attempt++ {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", err
		}
		name := hex.EncodeToString(raw[:]) + "." + extension
		target := filepath.Join(s.root, name)
		file, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if _, err := file.Write(data); err != nil {
			file.Close()
			_ = os.Remove(target)
			return "", err
		}
		if err := file.Close(); err != nil {
			_ = os.Remove(target)
			return "", err
		}
		return uploadPrefix + name, nil
	}
	return "", errors.New("media: could not allocate a unique filename")
}

func (s *LocalStorage) Delete(ctx context.Context, reference string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	name, err := s.safeName(reference)
	if err != nil {
		return err
	}
	err = os.Remove(filepath.Join(s.root, name))
	if errors.Is(err, os.ErrNotExist) {
		return domainerrors.ErrNotFound
	}
	return err
}

func (s *LocalStorage) safeName(reference string) (string, error) {
	if !strings.HasPrefix(reference, uploadPrefix) {
		return "", domainerrors.NewValidationError("cover", "has an invalid reference")
	}
	name := strings.TrimPrefix(reference, uploadPrefix)
	if name == "" || name != filepath.Base(name) || strings.Contains(name, "..") || strings.ContainsAny(name, `/\\`) {
		return "", domainerrors.NewValidationError("cover", "has an invalid reference")
	}
	return name, nil
}
