package storage

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LocalStoreConfig defines local filesystem storage behavior.
type LocalStoreConfig struct {
	RootDir       string
	PublicBaseURL string
}

// LocalStore persists uploads to local filesystem. This keeps storage swappable for S3 later.
type LocalStore struct {
	rootDir       string
	publicBaseURL string
}

func NewLocalStore(cfg LocalStoreConfig) *LocalStore {
	rootDir := strings.TrimSpace(cfg.RootDir)
	if rootDir == "" {
		rootDir = "tmp/uploads"
	}

	return &LocalStore{
		rootDir:       rootDir,
		publicBaseURL: strings.TrimRight(strings.TrimSpace(cfg.PublicBaseURL), "/"),
	}
}

func (s *LocalStore) Save(_ context.Context, key string, data []byte, contentType string) (ObjectInfo, error) {
	sanitizedKey := strings.TrimPrefix(filepath.Clean(strings.TrimSpace(key)), "/")
	if sanitizedKey == "" || sanitizedKey == "." {
		return ObjectInfo{}, fmt.Errorf("storage key is required")
	}

	fullPath := filepath.Join(s.rootDir, sanitizedKey)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return ObjectInfo{}, fmt.Errorf("create upload directory: %w", err)
	}

	if err := os.WriteFile(fullPath, data, 0o640); err != nil {
		return ObjectInfo{}, fmt.Errorf("write upload file: %w", err)
	}

	info := ObjectInfo{
		Key:         sanitizedKey,
		ContentType: contentType,
		SizeBytes:   int64(len(data)),
	}
	if s.publicBaseURL != "" {
		info.URL = s.publicBaseURL + "/" + strings.TrimPrefix(sanitizedKey, "/")
	}

	return info, nil
}
