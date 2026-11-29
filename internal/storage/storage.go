package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrNotFound indicates the requested storage key does not exist.
	ErrNotFound = errors.New("stored file not found")
	// ErrUnsafePath indicates a storage key attempted directory traversal or escaped the root directory.
	ErrUnsafePath = errors.New("unsafe storage key path")
)

// Store defines the persistence contract for uploaded dish assets.
type Store interface {
	Save(ctx context.Context, key string, r io.Reader) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// LocalStore stores uploaded assets inside an isolated root directory on the local filesystem.
type LocalStore struct {
	baseDir string
}

// NewLocalStore initializes a LocalStore rooted at baseDir, creating the directory if needed.
func NewLocalStore(baseDir string) (*LocalStore, error) {
	if strings.TrimSpace(baseDir) == "" {
		return nil, errors.New("upload directory must not be empty")
	}
	absBase, err := filepath.Abs(filepath.Clean(baseDir))
	if err != nil {
		return nil, fmt.Errorf("resolve upload directory: %w", err)
	}
	if err := os.MkdirAll(absBase, 0o755); err != nil {
		return nil, fmt.Errorf("create upload directory: %w", err)
	}
	return &LocalStore{baseDir: absBase}, nil
}

func (s *LocalStore) safePath(key string) (string, error) {
	if key == "" || strings.HasPrefix(key, "/") || strings.Contains(key, "\x00") || strings.Contains(key, "\\") {
		return "", ErrUnsafePath
	}
	if filepath.IsAbs(key) || filepath.VolumeName(key) != "" {
		return "", ErrUnsafePath
	}

	cleanBase := filepath.Clean(s.baseDir)
	dst := filepath.Clean(filepath.Join(cleanBase, filepath.FromSlash(key)))
	prefix := cleanBase + string(os.PathSeparator)
	if !strings.HasPrefix(dst, prefix) {
		return "", ErrUnsafePath
	}
	return dst, nil
}

// Save atomically writes r under key inside the local store root directory.
func (s *LocalStore) Save(ctx context.Context, key string, r io.Reader) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dst, err := s.safePath(key)
	if err != nil {
		return err
	}

	dir := filepath.Dir(dst)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create upload subdirectory: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".upload-*")
	if err != nil {
		return fmt.Errorf("create temporary upload file: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err := io.Copy(tmp, r); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write upload data: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temporary upload file: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return fmt.Errorf("commit upload file: %w", err)
	}

	cleanup = false
	return nil
}

// Open opens the asset at key for reading, returning ErrNotFound if absent.
func (s *LocalStore) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dst, err := s.safePath(key)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(dst)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("open stored file: %w", err)
	}
	return f, nil
}

// Delete removes the asset stored at key if present.
func (s *LocalStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	dst, err := s.safePath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(dst); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete stored file: %w", err)
	}
	return nil
}
