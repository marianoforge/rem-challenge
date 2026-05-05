package storage

import (
	"context"
	"errors"
	"io"
)

var (
	ErrUnsupportedMIME = errors.New("unsupported image type, allowed: image/jpeg, image/png, image/webp")
	ErrFileTooLarge    = errors.New("file exceeds maximum allowed size")
)

type PictureStore interface {
	Save(ctx context.Context, mimeType string, r io.Reader) (filename string, err error)
	Delete(ctx context.Context, filename string) error
	URL(filename string) string
}
