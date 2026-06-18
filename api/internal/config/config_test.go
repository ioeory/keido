package config_test

import (
	"testing"

	"github.com/keido/keido/api/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("KEIDO_ADDR", "")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Addr != ":8080" {
		t.Fatalf("Addr = %q, want :8080", cfg.Addr)
	}
	if cfg.DBDriver != "sqlite" {
		t.Fatalf("DBDriver = %q, want sqlite", cfg.DBDriver)
	}
	if len(cfg.JWTSecret) == 0 {
		t.Fatal("JWTSecret should not be empty")
	}
}

func TestLoadEnvOverride(t *testing.T) {
	t.Setenv("KEIDO_SITE_NAME", "My Blog")
	t.Setenv("KEIDO_JWT_SECRET", "test-secret-key-at-least-32-bytes-long")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SiteName != "My Blog" {
		t.Fatalf("SiteName = %q", cfg.SiteName)
	}
}

func TestValidateStorageS3MissingBucket(t *testing.T) {
	t.Setenv("KEIDO_STORAGE_DRIVER", "s3")
	t.Setenv("KEIDO_JWT_SECRET", "test-secret-key-at-least-32-bytes-long")
	t.Setenv("KEIDO_S3_BUCKET", "")
	_, err := config.Load()
	if err == nil {
		t.Fatal("expected error for s3 without bucket")
	}
}
