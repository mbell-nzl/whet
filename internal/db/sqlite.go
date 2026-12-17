// Package db provides SQLite connection management and migration runner.
package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite" // SQLite driver
)

// Open opens or creates a SQLite database at the given path.
// Use ":memory:" for an in-memory database (useful for testing).
// Configures WAL journal mode, foreign key enforcement, and busy timeout.
// Runs all pending migrations before returning.
func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err := applyPragmas(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}

	migrationsFS, err := migrationsSubFS()
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("get migrations fs: %w", err)
	}

	if err := Migrate(conn, migrationsFS); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	if err := Seed(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("seed database: %w", err)
	}

	return conn, nil
}

// applyPragmas sets required SQLite pragmas on the connection.
func applyPragmas(conn *sql.DB) error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA foreign_keys=ON",
		"PRAGMA busy_timeout=5000",
	}

	for _, pragma := range pragmas {
		if _, err := conn.Exec(pragma); err != nil {
			return fmt.Errorf("apply pragma %q: %w", pragma, err)
		}
	}

	return nil
}
