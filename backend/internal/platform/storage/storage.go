package storage

import "context"

// ObjectInfo represents metadata returned after a successful object write.
type ObjectInfo struct {
	Key         string
	URL         string
	ContentType string
	SizeBytes   int64
}

// Store is a provider-swappable object storage abstraction.
type Store interface {
	Save(ctx context.Context, key string, data []byte, contentType string) (ObjectInfo, error)
}
