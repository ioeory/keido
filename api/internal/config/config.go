package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
)

type Config struct {
	Addr          string
	DataDir       string
	SiteName      string
	JWTSecret     []byte
	DBDriver      string
	DBDSN         string
	StorageDriver string
	S3Endpoint    string
	S3Bucket      string
	S3Region      string
	S3AccessKey   string
	S3SecretKey   string
	S3PublicBase  string
	S3PathStyle   bool
	PublicURL     string
}

func Load() (*Config, error) {
	cfg := &Config{
		Addr:          env("KEIDO_ADDR", ":8080"),
		DataDir:       env("KEIDO_DATA_DIR", "data"),
		SiteName:      env("KEIDO_SITE_NAME", "Keido"),
		DBDriver:      env("KEIDO_DB_DRIVER", "sqlite"),
		DBDSN:         env("KEIDO_DB_DSN", "data/keido.db"),
		StorageDriver: env("KEIDO_STORAGE_DRIVER", "local"),
		S3Endpoint:    os.Getenv("KEIDO_S3_ENDPOINT"),
		S3Bucket:      os.Getenv("KEIDO_S3_BUCKET"),
		S3Region:      env("KEIDO_S3_REGION", "us-east-1"),
		S3AccessKey:   os.Getenv("KEIDO_S3_ACCESS_KEY"),
		S3SecretKey:   os.Getenv("KEIDO_S3_SECRET_KEY"),
		S3PublicBase:  os.Getenv("KEIDO_S3_PUBLIC_BASE"),
		S3PathStyle:   envBool("KEIDO_S3_PATH_STYLE", false),
		PublicURL:     os.Getenv("KEIDO_PUBLIC_URL"),
	}
	if err := cfg.ValidateStorage(); err != nil {
		return nil, err
	}
	secret := os.Getenv("KEIDO_JWT_SECRET")
	if secret == "" {
		b := make([]byte, 32)
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("jwt secret: %w", err)
		}
		secret = hex.EncodeToString(b)
	}
	cfg.JWTSecret = []byte(secret)
	return cfg, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	switch v {
	case "1", "true", "TRUE", "yes", "YES", "on", "ON":
		return true
	case "0", "false", "FALSE", "no", "NO", "off", "OFF":
		return false
	default:
		return def
	}
}

func (c *Config) ValidateStorage() error {
	if c.StorageDriver != "s3" {
		return nil
	}
	if c.S3Bucket == "" {
		return fmt.Errorf("KEIDO_S3_BUCKET is required when KEIDO_STORAGE_DRIVER=s3")
	}
	if c.S3AccessKey == "" || c.S3SecretKey == "" {
		return fmt.Errorf("KEIDO_S3_ACCESS_KEY and KEIDO_S3_SECRET_KEY are required when KEIDO_STORAGE_DRIVER=s3")
	}
	return nil
}
