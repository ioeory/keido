package storage

import (
	"context"
	"io"
)

type MediaMeta struct {
	Key      string
	MimeType string
	Size     int64
	Width    int
	Height   int
}

type Storage interface {
	Put(ctx context.Context, key string, reader io.Reader, meta MediaMeta) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
	URL(key string) string
}
