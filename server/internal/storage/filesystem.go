package storage

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

var mimeToExt = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type filesystemStore struct {
	dir      string
	baseURL  string
	maxBytes int64
}

func NewFilesystem(dir, baseURL string, maxBytes int64) (PictureStore, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create uploads dir: %w", err)
	}
	return &filesystemStore{dir: dir, baseURL: baseURL, maxBytes: maxBytes}, nil
}

func (s *filesystemStore) Save(_ context.Context, mimeType string, r io.Reader) (string, error) {
	ext, ok := mimeToExt[mimeType]
	if !ok {
		return "", ErrUnsupportedMIME
	}

	limited := io.LimitReader(r, s.maxBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", fmt.Errorf("read upload: %w", err)
	}
	if int64(len(data)) > s.maxBytes {
		return "", ErrFileTooLarge
	}

	filename, err := randomFilename(ext)
	if err != nil {
		return "", fmt.Errorf("generate filename: %w", err)
	}

	if err := os.WriteFile(filepath.Join(s.dir, filename), data, 0644); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return filename, nil
}

func (s *filesystemStore) Delete(_ context.Context, filename string) error {
	err := os.Remove(filepath.Join(s.dir, filename))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func (s *filesystemStore) URL(filename string) string {
	return s.baseURL + "/uploads/" + filename
}

func randomFilename(ext string) (string, error) {
	b := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x%s", b[0:4], b[4:6], b[6:8], b[8:10], b[10:], ext), nil
}
