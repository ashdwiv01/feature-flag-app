package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite" // SQLite driver
)

var db *sql.DB

// InitDB initializes the SQLite database connection
func InitDB() {
	var err error
	db, err = sql.Open("sqlite", "./feature_flag_service.db") // SQLite database file
	if err != nil {
		log.Fatalf("Failed to connect to the SQLite database: %v", err)
	}

	// Test the connection
	if err = db.Ping(); err != nil {
		log.Fatalf("Failed to ping the SQLite database: %v", err)
	}
}

// GetDB returns the database connection
func GetDB() *sql.DB {
	return db
}

// CreateSchema creates the necessary database schema if it doesn't exist
func CreateSchema() {
	query := `CREATE TABLE IF NOT EXISTS flags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		enabled BOOLEAN NOT NULL
	)`

	if _, err := db.Exec(query); err != nil {
		log.Fatalf("Failed to create schema: %v", err)
	}
}
