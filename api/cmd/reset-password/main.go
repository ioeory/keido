package main

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"

	"github.com/keido/keido/api/internal/model"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: reset-password <db-path> <new-password>")
		os.Exit(1)
	}
	dbPath := os.Args[1]
	password := os.Args[2]

	hash, err := model.HashPassword(password)
	if err != nil {
		panic(err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		panic(err)
	}
	defer db.Close()

	res, err := db.Exec("UPDATE users SET password_hash=? WHERE username='admin'", hash)
	if err != nil {
		panic(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		fmt.Fprintln(os.Stderr, "no admin user found")
		os.Exit(1)
	}
	fmt.Println("ok")
}
