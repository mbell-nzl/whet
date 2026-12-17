package testutil_test

import (
	"testing"

	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTestDB_ReturnsDB(t *testing.T) {
	conn := testutil.NewTestDB(t)
	require.NotNil(t, conn)

	// Verify it's a working DB
	var result int
	row := conn.QueryRow("SELECT 1")
	require.NoError(t, row.Scan(&result))
	assert.Equal(t, 1, result)
}

func TestNewTestDB_HasSchemaMigrationsTable(t *testing.T) {
	conn := testutil.NewTestDB(t)

	// schema_migrations table must exist (migrations ran)
	var name string
	row := conn.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name='schema_migrations'")
	require.NoError(t, row.Scan(&name))
	assert.Equal(t, "schema_migrations", name)
}

func TestNewTestDB_CleanupRegistered(t *testing.T) {
	// We can't easily test that Cleanup was called, but we can verify
	// that calling NewTestDB multiple times (e.g., in subtests) works fine
	t.Run("subtest1", func(t *testing.T) {
		conn := testutil.NewTestDB(t)
		require.NotNil(t, conn)
	})
	t.Run("subtest2", func(t *testing.T) {
		conn := testutil.NewTestDB(t)
		require.NotNil(t, conn)
	})
}
