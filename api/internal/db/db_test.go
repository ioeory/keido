package db

import (
	"path/filepath"
	"testing"
)

func TestOpenAndMigrate(t *testing.T) {
	dir := t.TempDir()
	dsn := filepath.Join(dir, "test.db")
	database, err := Open(dsn)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer database.Close()
	if err := Migrate(database); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	tables := []string{"users", "invites", "posts", "comments", "tasks", "media", "settings"}
	for _, table := range tables {
		var name string
		err := database.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("table %s not found: %v", table, err)
		}
	}
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM pragma_table_info('users') WHERE name='role'").Scan(&count); err != nil || count != 1 {
		t.Error("users.role column missing")
	}
}

func TestOpenReusesFile(t *testing.T) {
	dir := t.TempDir()
	dsn := filepath.Join(dir, "test.db")
	db1, err := Open(dsn)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	if err := Migrate(db1); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	db1.Exec("INSERT INTO settings (key, value) VALUES ('k', 'v')")
	db1.Close()
	db2, err := Open(dsn)
	if err != nil {
		t.Fatalf("second Open: %v", err)
	}
	defer db2.Close()
	var v string
	if err := db2.QueryRow("SELECT value FROM settings WHERE key='k'").Scan(&v); err != nil {
		t.Errorf("data not persisted: %v", err)
	}
	if v != "v" {
		t.Errorf("expected v, got %s", v)
	}
}
