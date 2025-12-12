package main

import (
	"log"

    "github.com/Zahidmohd/auth-golang-cookies/internal/config"
    "github.com/Zahidmohd/auth-golang-cookies/internal/db"

)

func main() {
	cfg := config.Load()

	dbPath := cfg.DatabaseURL // from .env, e.g. "auth.db" or "file:auth.db?_foreign_keys=1"
	migrations := "migrations/0001_create_users_and_sessions.sql"

	sqlDB, err := db.NewSQLite(dbPath, migrations)
	if err != nil {
		log.Fatalf("failed to open sqlite: %v", err)
	}
	defer sqlDB.Close()

	// quick sanity check: list tables
	rows, err := sqlDB.Query(`SELECT name FROM sqlite_master WHERE type='table'`)
	if err != nil {
		log.Fatalf("query sqlite_master: %v", err)
	}
	defer rows.Close()
	log.Println("sqlite tables:")
	for rows.Next() {
		var name string
		_ = rows.Scan(&name)
		log.Println(" -", name)
	}

	log.Println("startup successful (sqlite)")
}
