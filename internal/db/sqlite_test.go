package db_test

import (
	"testing"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpen_InMemory(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	require.NotNil(t, conn)
	t.Cleanup(func() { _ = conn.Close() })
}

func TestOpen_PragmaWAL(t *testing.T) {
	// WAL mode requires a file-based database; :memory: always uses "memory" mode.
	dir := t.TempDir()
	path := dir + "/wal_test.db"
	conn, err := db.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	var mode string
	row := conn.QueryRow("PRAGMA journal_mode")
	require.NoError(t, row.Scan(&mode))
	assert.Equal(t, "wal", mode)
}

func TestOpen_PragmaForeignKeys(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	var fk int
	row := conn.QueryRow("PRAGMA foreign_keys")
	require.NoError(t, row.Scan(&fk))
	assert.Equal(t, 1, fk)
}

func TestOpen_PragmaBusyTimeout(t *testing.T) {
	conn, err := db.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close() })

	var timeout int
	row := conn.QueryRow("PRAGMA busy_timeout")
	require.NoError(t, row.Scan(&timeout))
	assert.Equal(t, 5000, timeout)
}

func TestOpen_FileDB(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/test.db"

	conn, err := db.Open(path)
	require.NoError(t, err)
	require.NotNil(t, conn)
	t.Cleanup(func() { _ = conn.Close() })

	// Verify connection works
	var result int
	row := conn.QueryRow("SELECT 1")
	require.NoError(t, row.Scan(&result))
	assert.Equal(t, 1, result)
}
