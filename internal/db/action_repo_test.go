package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActionRepo_InsertListGetAndUpdate(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	actionRepo := db.NewActionRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	seedActionPeople(t, ctx, personRepo, now)

	first := &db.ActionItem{
		ID:            "action-1",
		PersonID:      "person-1",
		Description:   "Send promotion rubric",
		OwnerKind:     "report",
		OwnerPersonID: "person-2",
		Status:        "open",
		DueDate:       "2026-04-03",
		SourceType:    "standalone",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	second := &db.ActionItem{
		ID:          "action-2",
		PersonID:    "self-1",
		Description: "Book team offsite venue",
		OwnerKind:   "self",
		Status:      "open",
		SourceType:  "standalone",
		CreatedAt:   now.Add(time.Minute),
		UpdatedAt:   now.Add(time.Minute),
	}

	require.NoError(t, actionRepo.InsertAction(ctx, first))
	require.NoError(t, actionRepo.InsertAction(ctx, second))

	allOpen, err := actionRepo.ListOpenActions(ctx)
	require.NoError(t, err)
	require.Len(t, allOpen, 2)
	assert.Equal(t, "action-2", allOpen[0].ID)
	assert.Equal(t, "Test User", allOpen[0].PersonName)
	assert.Equal(t, "action-1", allOpen[1].ID)
	assert.Equal(t, "Alex Chen", allOpen[1].PersonName)
	assert.Equal(t, "Sam Torres", allOpen[1].OwnerPersonName)

	personOpen, err := actionRepo.ListOpenActionsByPerson(ctx, "person-1")
	require.NoError(t, err)
	require.Len(t, personOpen, 1)
	assert.Equal(t, "action-1", personOpen[0].ID)

	got, err := actionRepo.GetAction(ctx, "action-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Alex Chen", got.PersonName)
	assert.Equal(t, "report", got.OwnerKind)
	assert.Equal(t, "Sam Torres", got.OwnerPersonName)
	assert.Equal(t, "standalone", got.SourceType)

	completedAt := now.Add(2 * time.Hour)
	got.Status = "completed"
	got.CompletedAt = &completedAt
	got.UpdatedAt = completedAt

	require.NoError(t, actionRepo.UpdateAction(ctx, got))

	updated, err := actionRepo.GetAction(ctx, "action-1")
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "completed", updated.Status)
	require.NotNil(t, updated.CompletedAt)
	assert.Equal(t, completedAt, updated.CompletedAt.UTC())

	personOpen, err = actionRepo.ListOpenActionsByPerson(ctx, "person-1")
	require.NoError(t, err)
	assert.Empty(t, personOpen)
}

func TestActionRepo_GetAction_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewActionRepository(conn)

	action, err := repo.GetAction(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, action)
}

func TestActionRepo_ResolveActionID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	actionRepo := db.NewActionRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	seedActionPeople(t, ctx, personRepo, now)

	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "550e8400-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Send rubric",
		OwnerKind:   "manager",
		Status:      "open",
		SourceType:  "standalone",
		CreatedAt:   now,
		UpdatedAt:   now,
	}))
	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "11111111-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Follow up",
		OwnerKind:   "manager",
		Status:      "open",
		SourceType:  "standalone",
		CreatedAt:   now.Add(time.Minute),
		UpdatedAt:   now.Add(time.Minute),
	}))

	resolved, err := actionRepo.ResolveActionID(ctx, "11111111")
	require.NoError(t, err)
	assert.Equal(t, "11111111-e29b-41d4-a716-446655440000", resolved)

	_, err = actionRepo.ResolveActionID(ctx, "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestActionRepo_ListActionsByIDPrefix(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	actionRepo := db.NewActionRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	seedActionPeople(t, ctx, personRepo, now)

	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "550e8400-e29b-41d4-a716-446655440000",
		PersonID:    "person-1",
		Description: "Send rubric",
		OwnerKind:   "manager",
		Status:      "open",
		SourceType:  "standalone",
		CreatedAt:   now,
		UpdatedAt:   now,
	}))
	require.NoError(t, actionRepo.InsertAction(ctx, &db.ActionItem{
		ID:          "550e8400-e29b-41d4-a716-446655440001",
		PersonID:    "person-2",
		Description: "Review packet",
		OwnerKind:   "manager",
		Status:      "open",
		SourceType:  "standalone",
		CreatedAt:   now.Add(time.Minute),
		UpdatedAt:   now.Add(time.Minute),
	}))

	matches, err := actionRepo.ListActionsByIDPrefix(ctx, "550e84")
	require.NoError(t, err)
	require.Len(t, matches, 2)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", matches[0].ID)
	assert.Equal(t, "Alex Chen", matches[0].PersonName)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440001", matches[1].ID)

	matches, err = actionRepo.ListActionsByIDPrefix(ctx, "5")
	require.NoError(t, err)
	require.Len(t, matches, 2)
}

func seedActionPeople(
	t *testing.T,
	ctx context.Context,
	repo db.PersonRepository,
	now time.Time,
) {
	t.Helper()

	people := []db.Person{
		{
			ID:           "self-1",
			Name:         "Test User",
			Relationship: "self",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "person-2",
			Name:         "Sam Torres",
			Relationship: "report",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	}

	for _, person := range people {
		person := person
		require.NoError(t, repo.InsertPerson(ctx, &person))
	}
}
