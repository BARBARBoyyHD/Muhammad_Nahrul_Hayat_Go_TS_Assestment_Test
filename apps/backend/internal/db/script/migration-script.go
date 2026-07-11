package script

import (
	"database/sql"
	"embed"
	"fmt"
	"sort"
	"strings"
)

//go:embed migration/*.up.sql migration/*.down.sql
var migrationFiles embed.FS

func MigrateDB(db *sql.DB) error {
	if err := ensureSchemaTable(db); err != nil {
		return err
	}

	files, err := getUpFiles()
	if err != nil {
		return err
	}

	for _, file := range files {
		version := strings.TrimSuffix(file, ".up.sql")

		applied, err := isApplied(db, version)
		if err != nil {
			return err
		}
		if applied {
			fmt.Printf("Skipping migration: %s (already applied)\n", file)
			continue
		}

		if err := executeUp(db, file, version); err != nil {
			return fmt.Errorf("failed migration %s: %w", file, err)
		}

		fmt.Printf("Migration successfully applied: %s\n", file)
	}

	return nil
}

func RollbackDB(db *sql.DB, steps int) error {
	if err := ensureSchemaTable(db); err != nil {
		return err
	}

	versions, err := getAppliedVersions(db)
	if err != nil {
		return err
	}

	if steps <= 0 || steps > len(versions) {
		steps = len(versions)
	}

	for i := steps - 1; i >= 0; i-- {
		version := versions[i]

		if err := executeDown(db, version); err != nil {
			return fmt.Errorf("failed rollback %s: %w", version, err)
		}

		if _, err := db.Exec("DELETE FROM schema_migrations WHERE version = ?", version); err != nil {
			return fmt.Errorf("failed to remove migration record %s: %w", version, err)
		}

		fmt.Printf("Rollback successfully applied: %s.down.sql\n", version)
	}

	return nil
}

func ensureSchemaTable(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY
		)
	`)
	return err
}

func getUpFiles() ([]string, error) {
	entries, err := migrationFiles.ReadDir("migration")
	if err != nil {
		return nil, fmt.Errorf("failed to read migration directory: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(entry.Name(), ".up.sql") {
			files = append(files, entry.Name())
		}
	}

	sort.Strings(files)
	return files, nil
}

func isApplied(db *sql.DB, version string) (bool, error) {
	var exists bool
	err := db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = ?)", version,
	).Scan(&exists)
	return exists, err
}

func executeUp(db *sql.DB, filename, version string) error {
	script, err := migrationFiles.ReadFile("migration/" + filename)
	if err != nil {
		return fmt.Errorf("failed reading %s: %w", filename, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(string(script)); err != nil {
		return fmt.Errorf("failed executing %s: %w", filename, err)
	}

	if _, err := tx.Exec("INSERT INTO schema_migrations(version) VALUES (?)", version); err != nil {
		return fmt.Errorf("failed recording %s: %w", version, err)
	}

	return tx.Commit()
}

func executeDown(db *sql.DB, version string) error {
	filename := version + ".down.sql"
	data, err := migrationFiles.ReadFile("migration/" + filename)
	if err != nil {
		return fmt.Errorf("failed reading %s: %w", filename, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(string(data)); err != nil {
		return fmt.Errorf("failed executing %s: %w", filename, err)
	}

	return tx.Commit()
}

func getAppliedVersions(db *sql.DB) ([]string, error) {
	rows, err := db.Query("SELECT version FROM schema_migrations ORDER BY version ASC")
	if err != nil {
		return nil, fmt.Errorf("failed to query schema_migrations: %w", err)
	}
	defer rows.Close()

	var versions []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		versions = append(versions, v)
	}

	return versions, rows.Err()
}
