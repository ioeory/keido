package storage

import (
	"fmt"
	"path/filepath"

	"github.com/keido/keido/api/internal/config"
)

func NewFromConfig(cfg *config.Config) (Storage, error) {
	switch cfg.StorageDriver {
	case "s3":
		if err := cfg.ValidateStorage(); err != nil {
			return nil, err
		}
		return NewS3Storage(S3Config{
			Endpoint:   cfg.S3Endpoint,
			Bucket:     cfg.S3Bucket,
			Region:     cfg.S3Region,
			AccessKey:  cfg.S3AccessKey,
			SecretKey:  cfg.S3SecretKey,
			PublicURL:  cfg.PublicURL,
			PublicBase: cfg.S3PublicBase,
			PathStyle:  cfg.S3PathStyle,
		})
	case "local", "":
		return NewLocalStorage(filepath.Join(cfg.DataDir, "uploads"), cfg.PublicURL), nil
	default:
		return nil, fmt.Errorf("unknown storage driver %q", cfg.StorageDriver)
	}
}
