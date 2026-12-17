// Package testutil provides test helpers shared across packages.
package testutil

import (
	"database/sql"
	"testing"

	"github.com/mbell-nzl/whet/internal/db"
)

// NewTestDB creates an in-memory SQLite database with all migrations applied.
// It registers a cleanup function via t.Cleanup to close the database when the
// test completes. Fails the test immediately if setup fails.
func NewTestDB(t *testing.T) *sql.DB {
	t.Helper()

	conn, err := db.Open(":memory:")
	if err != nil {
		t.Fatalf("testutil.NewTestDB: open in-memory db: %v", err)
	}
	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)

	t.Cleanup(func() {
		if err := conn.Close(); err != nil {
			t.Errorf("testutil.NewTestDB cleanup: close db: %v", err)
		}
	})

	return conn
}
