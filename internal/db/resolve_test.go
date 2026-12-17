package db

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveIDByPrefix(t *testing.T) {
	ctx := context.Background()
	conn, err := Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
	})
	personRepo := NewPersonRepository(conn)
	now := time.Date(2026, 4, 2, 9, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	insertGoal := func(id string) {
		t.Helper()
		_, err := conn.ExecContext(ctx, `
			INSERT INTO goals (id, person_id, title, status, created_at, updated_at)
			VALUES (?, ?, ?, 'open', ?, ?)`,
			id,
			"person-1",
			id,
			now.Format(sortableTimestampLayout),
			now.Format(sortableTimestampLayout),
		)
		require.NoError(t, err)
	}

	insertGoal("550e8400-e29b-41d4-a716-446655440000")
	insertGoal("550e8400-e29b-41d4-a716-999999999999")
	insertGoal("11111111-e29b-41d4-a716-446655440000")

	t.Run("unique prefix", func(t *testing.T) {
		got, err := resolveIDByPrefix(ctx, conn, "goals", "11111111")
		require.NoError(t, err)
		assert.Equal(t, "11111111-e29b-41d4-a716-446655440000", got)
	})

	t.Run("full id still works", func(t *testing.T) {
		got, err := resolveIDByPrefix(ctx, conn, "goals", "11111111-e29b-41d4-a716-446655440000")
		require.NoError(t, err)
		assert.Equal(t, "11111111-e29b-41d4-a716-446655440000", got)
	})

	t.Run("ambiguous prefix", func(t *testing.T) {
		_, err := resolveIDByPrefix(ctx, conn, "goals", "550e8400")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "ambiguous")
		assert.Contains(t, err.Error(), "550e8400-e29b-41d4-a716-446655440000")
		assert.Contains(t, err.Error(), "550e8400-e29b-41d4-a716-999999999999")
	})

	t.Run("missing prefix", func(t *testing.T) {
		_, err := resolveIDByPrefix(ctx, conn, "goals", "missing")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "not found")
	})
}
