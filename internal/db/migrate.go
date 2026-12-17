package db

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"time"
)

//go:embed migrations
var embeddedMigrations embed.FS

// migrationsSubFS returns the embedded migrations directory as a sub-filesystem
// rooted at "migrations/", so callers see files directly without path prefix.
func migrationsSubFS() (fs.FS, error) {
	sub, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("create migrations sub-fs: %w", err)
	}
	return sub, nil
}

const createSchemaMigrationsSQL = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT PRIMARY KEY,
    applied_at TEXT NOT NULL
);
`

// Migrate applies all pending migrations from the given filesystem.
// Migrations are SQL files sorted by filename in ascending order.
// Already-applied migrations (tracked in schema_migrations) are skipped.
// Returns an error that includes the migration filename if a migration fails.
func Migrate(conn *sql.DB, migrations fs.FS) error {
	if _, err := conn.Exec(createSchemaMigrationsSQL); err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	files, err := listSQLFiles(migrations)
	if err != nil {
		return err
	}

	applied, err := loadAppliedMigrations(conn)
	if err != nil {
		return err
	}

	for _, filename := range files {
		if applied[filename] {
			continue
		}

		if err := applyMigration(conn, migrations, filename); err != nil {
			return err
		}
	}

	return nil
}

// listSQLFiles returns all *.sql filenames from the filesystem, sorted ascending.
// The filesystem is expected to be rooted at "." with files directly accessible
// (i.e., no subdirectory prefix needed).
func listSQLFiles(migrations fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(migrations, ".")
	if err != nil {
		return nil, fmt.Errorf("read migrations directory: %w", err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if len(name) > 4 && name[len(name)-4:] == ".sql" {
			files = append(files, name)
		}
	}

	sort.Strings(files)
	return files, nil
}

// loadAppliedMigrations returns a set of migration filenames already recorded.
func loadAppliedMigrations(conn *sql.DB) (map[string]bool, error) {
	rows, err := conn.Query("SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("query applied migrations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan migration version: %w", err)
		}
		applied[version] = true
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate applied migrations: %w", err)
	}

	return applied, nil
}

// applyMigration reads and executes one migration file, then records it.
func applyMigration(conn *sql.DB, migrations fs.FS, filename string) error {
	data, err := fs.ReadFile(migrations, filename)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", filename, err)
	}

	if _, err := conn.Exec(string(data)); err != nil {
		return fmt.Errorf("apply migration %s: %w", filename, err)
	}

	appliedAt := time.Now().UTC().Format(time.RFC3339)
	_, err = conn.Exec(
		"INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)",
		filename, appliedAt,
	)
	if err != nil {
		return fmt.Errorf("record migration %s: %w", filename, err)
	}

	return nil
}
