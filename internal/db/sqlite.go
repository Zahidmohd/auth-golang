package db

import (
	"database/sql"
	"fmt"
	"io/ioutil"
	"log"
	"path/filepath"

	_ "modernc.org/sqlite"

)

// NewSQLite opens (or creates) the sqlite database at path and runs migrations found at migrationsPath.
// dbPath example: "auth.db" or "file:auth.db?_foreign_keys=1"
func NewSQLite(dbPath string, migrationsPath string) (*sql.DB, error) {
	// Open DB. The driver name is "sqlite3".
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	// Ensure foreign keys are enforced
	if _, err := db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	// Run migrations: read the SQL file and execute it as a single statement batch.
	if migrationsPath != "" {
		absPath, _ := filepath.Abs(migrationsPath)
		b, err := ioutil.ReadFile(absPath)
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("read migration: %w", err)
		}
		sqlStmt := string(b)
		// Execute statements. sqlite3 driver supports Exec with multiple statements.
		if _, err := db.Exec(sqlStmt); err != nil {
			db.Close()
			return nil, fmt.Errorf("exec migration: %w", err)
		}
		log.Printf("sqlite: applied migration %s", migrationsPath)
	}

	return db, nil
}
