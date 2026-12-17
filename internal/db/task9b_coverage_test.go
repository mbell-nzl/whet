package db

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTask9b_MapAgendaResolveError(t *testing.T) {
	t.Parallel()

	err := mapAgendaResolveError("  abc123  ", errors.New(`record "abc123" was not found`))
	require.EqualError(t, err, `topic "abc123" was not found`)

	err = mapAgendaResolveError("abc123", errors.New("id prefix is ambiguous: a1, a2"))
	require.EqualError(t, err, `topic id prefix "abc123" is ambiguous: a1, a2`)

	root := errors.New("db down")
	err = mapAgendaResolveError("abc123", root)
	require.ErrorContains(t, err, "resolve topic id")
	assert.ErrorIs(t, err, root)
}

func TestTask9b_ExtractResolveMatches(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "a1, a2", extractResolveMatches("id prefix is ambiguous: a1, a2"))
	assert.Equal(t, "already formatted", extractResolveMatches("already formatted"))
}

func TestTask9b_BoolToInt(t *testing.T) {
	t.Parallel()

	assert.Equal(t, 1, boolToInt(true))
	assert.Equal(t, 0, boolToInt(false))
}

func TestTask9b_AssertRowsAffected(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		err := assertRowsAffected(fakeResult{rowsAffected: 1}, "update meeting section", "id-1")
		require.NoError(t, err)
	})

	t.Run("rows affected error", func(t *testing.T) {
		root := errors.New("rows affected failed")
		err := assertRowsAffected(fakeResult{rowsAffectedErr: root}, "update meeting section", "id-1")
		require.ErrorContains(t, err, "update meeting section rows affected")
		assert.ErrorIs(t, err, root)
	})

	t.Run("no rows updated", func(t *testing.T) {
		err := assertRowsAffected(fakeResult{}, "update meeting section", "id-1")
		require.EqualError(t, err, "update meeting section: no rows updated for id id-1")
	})
}

type fakeResult struct {
	rowsAffected    int64
	rowsAffectedErr error
}

func (r fakeResult) LastInsertId() (int64, error) {
	return 0, errors.New("unused")
}

func (r fakeResult) RowsAffected() (int64, error) {
	if r.rowsAffectedErr != nil {
		return 0, r.rowsAffectedErr
	}
	return r.rowsAffected, nil
}

var _ sql.Result = fakeResult{}
