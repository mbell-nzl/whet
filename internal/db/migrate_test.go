package db_test

import (
	"database/sql"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openTestDB opens a raw in-memory SQLite connection without running any
// embedded migrations. This keeps migration unit tests isolated so they can
// supply their own fstest.MapFS and assert exact schema_migrations counts.
func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	// Use sql.Open directly (not db.Open) to avoid applying the embedded
	// migrations, which would skew schema_migrations counts in these tests.
	conn, err := sql.Open("sqlite", ":memory:")
	require.NoError(t, err)
	// Enable foreign keys for tests that might need them.
	_, err = conn.Exec("PRAGMA foreign_keys=ON")
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func TestMigrate_EmptyDir(t *testing.T) {
	conn := openTestDB(t)
	emptyFS := fstest.MapFS{}
	err := db.Migrate(conn, emptyFS)
	require.NoError(t, err)
}

func TestMigrate_CreatesSchemaMigrationsTable(t *testing.T) {
	conn := openTestDB(t)
	emptyFS := fstest.MapFS{}
	err := db.Migrate(conn, emptyFS)
	require.NoError(t, err)

	// Table should exist
	var name string
	row := conn.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='schema_migrations'")
	require.NoError(t, row.Scan(&name))
	assert.Equal(t, "schema_migrations", name)
}

func TestMigrate_AppliesMigrationsInOrder(t *testing.T) {
	conn := openTestDB(t)
	migrations := fstest.MapFS{
		"001_first.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE first (id INTEGER PRIMARY KEY);"),
		},
		"002_second.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE second (id INTEGER PRIMARY KEY);"),
		},
	}

	err := db.Migrate(conn, migrations)
	require.NoError(t, err)

	// Both tables should exist
	var count int
	row := conn.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name IN ('first','second')")
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 2, count)
}

func TestMigrate_RecordsAppliedMigrations(t *testing.T) {
	conn := openTestDB(t)
	migrations := fstest.MapFS{
		"001_first.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE first (id INTEGER PRIMARY KEY);"),
		},
	}

	err := db.Migrate(conn, migrations)
	require.NoError(t, err)

	var version, appliedAt string
	row := conn.QueryRow("SELECT version, applied_at FROM schema_migrations WHERE version = '001_first.sql'")
	require.NoError(t, row.Scan(&version, &appliedAt))
	assert.Equal(t, "001_first.sql", version)
	assert.NotEmpty(t, appliedAt)
}

func TestMigrate_Idempotent(t *testing.T) {
	conn := openTestDB(t)
	migrations := fstest.MapFS{
		"001_first.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE first (id INTEGER PRIMARY KEY);"),
		},
	}

	// Apply twice
	err := db.Migrate(conn, migrations)
	require.NoError(t, err)

	err = db.Migrate(conn, migrations)
	require.NoError(t, err)

	// Only one record in schema_migrations
	var count int
	row := conn.QueryRow("SELECT COUNT(*) FROM schema_migrations")
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 1, count)
}

func TestMigrate_ErrorOnBadSQL(t *testing.T) {
	conn := openTestDB(t)
	migrations := fstest.MapFS{
		"001_bad.sql": &fstest.MapFile{
			Data: []byte("THIS IS NOT VALID SQL !!!;"),
		},
	}

	err := db.Migrate(conn, migrations)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "001_bad.sql")
}

func TestMigrate_OnlyAppliesPendingMigrations(t *testing.T) {
	conn := openTestDB(t)

	// First run with just migration 001
	firstRun := fstest.MapFS{
		"001_first.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE first (id INTEGER PRIMARY KEY);"),
		},
	}
	err := db.Migrate(conn, firstRun)
	require.NoError(t, err)

	// Second run adds migration 002
	secondRun := fstest.MapFS{
		"001_first.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE first (id INTEGER PRIMARY KEY);"),
		},
		"002_second.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE second (id INTEGER PRIMARY KEY);"),
		},
	}
	err = db.Migrate(conn, secondRun)
	require.NoError(t, err)

	var count int
	row := conn.QueryRow("SELECT COUNT(*) FROM schema_migrations")
	require.NoError(t, row.Scan(&count))
	assert.Equal(t, 2, count)
}

func TestMigrate_SortsNumerically(t *testing.T) {
	conn := openTestDB(t)
	// Use a map FS where the order is not guaranteed - rely on filename sorting
	migrations := fstest.MapFS{
		"002_add_col.sql": &fstest.MapFile{
			Data: []byte("ALTER TABLE items ADD COLUMN name TEXT;"),
		},
		"001_create.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE items (id INTEGER PRIMARY KEY);"),
		},
	}

	// If run in wrong order, ALTER TABLE would fail (table doesn't exist yet)
	err := db.Migrate(conn, migrations)
	require.NoError(t, err)
}

// Ensure Migrate accepts fs.FS interface (compile-time check via test)
func TestMigrate_AcceptsFS(t *testing.T) {
	conn := openTestDB(t)
	var fsys fs.FS = fstest.MapFS{}
	err := db.Migrate(conn, fsys)
	require.NoError(t, err)
}
