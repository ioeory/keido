package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/keido/keido/api/internal/config"
	"github.com/keido/keido/api/internal/db"
	"github.com/keido/keido/api/internal/server"
	"github.com/keido/keido/api/internal/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	if err := os.MkdirAll(cfg.DataDir, 0755); err != nil {
		log.Fatalf("data dir: %v", err)
	}

	dsn := cfg.DBDSN
	if !filepath.IsAbs(dsn) {
		dsn = filepath.Join(cfg.DataDir, dsn)
	}
	database, err := db.Open(dsn)
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	var store storage.Storage
	if cfg.StorageDriver == "s3" {
		log.Println("storage: s3 not configured in v2 stub; using local")
	}
	store = storage.NewLocalStorage(
		filepath.Join(cfg.DataDir, "uploads"),
		fmt.Sprintf("http://localhost%s", cfg.Addr),
	)

	r := server.New(database, cfg, store)
	fmt.Printf("keido api starting on %s\n", cfg.Addr)
	if err := r.Run(cfg.Addr); err != nil {
		log.Fatal(err)
	}
}
