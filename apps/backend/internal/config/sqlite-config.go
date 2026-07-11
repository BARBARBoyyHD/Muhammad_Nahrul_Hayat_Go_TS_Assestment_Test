package config

import (
	"database/sql"
	"fmt"
	"backend/internal/db/script"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	path := os.Getenv("DATABASE_PATH")
	if path == "" {
		path = "internal/db/vouchers.db"
	}
	dir := filepath.Dir(path)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}
	}

	dsn := path + "?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)"

	var err error
	if DB, err = sql.Open("sqlite", dsn); err != nil {
		log.Fatal("Database connection error: ", err)
	}

	DB.SetMaxOpenConns(1)

	if err = DB.Ping(); err != nil {
		log.Fatalf("Database connection check failed: %v", err)
	}

	fmt.Print("Database connection completed successfully\n")
}

func RunMigrations() {
	if err := script.MigrateDB(DB); err != nil {
		log.Fatalf("Database migration crashed: %v", err)
	}
	fmt.Print("Database migration completed successfully\n")
}