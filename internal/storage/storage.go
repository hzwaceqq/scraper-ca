package storage

import (
	"database/sql"
	"fmt"
	"kolsnipe/internal/logger"
	"os"

	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(path string) (*sql.DB, error) {
	logger.Infof("database file check")

	if _, err := os.Stat(path); os.IsNotExist(err) {
		logger.Infof("creating new database: %s", path)
	} else {
		logger.Infof("using existing database: %s", path)
	}

	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	logger.Debugf("opening database connection")

	if err := runMigrations(db); err != nil {
		return nil, err
	}

	return db, nil
}

func runMigrations(db *sql.DB) error {
	logger.Infof("running database migrations")

	queries := []string{
		`CREATE TABLE IF NOT EXISTS sources (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            source_id TEXT NOT NULL,
            username TEXT,
            user_chat_id INTEGER,
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP
        )`,
		`CREATE TABLE IF NOT EXISTS detected_tokens (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            token TEXT NOT NULL,
            blockchain TEXT NOT NULL,
            source_id TEXT NOT NULL DEFAULT '',
            created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
            message_ts INTEGER NOT NULL DEFAULT 0,
            UNIQUE(token, source_id, blockchain)
        )`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
	}
	return nil
}

func PrepareStmt(db *sql.DB, query string) *sql.Stmt {
	stmt, err := db.Prepare(query)
	if err != nil {
		log.Fatalf("failed to prepare statement %q: %v", query, err)
	}
	return stmt
}
