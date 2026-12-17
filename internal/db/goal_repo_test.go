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

func TestGoalRepo_InsertListGetAndUpdate(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	goalRepo := db.NewGoalRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	seedGoalPeople(t, ctx, personRepo, now)

	first := &db.Goal{
		ID:          "goal-1",
		PersonID:    "person-1",
		Title:       "Own Q3 roadmap",
		Description: "Draft and align the roadmap",
		Status:      "open",
		DueDate:     "2026-04-10",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	secondCompletedAt := now.Add(3 * time.Hour)
	second := &db.Goal{
		ID:          "goal-2",
		PersonID:    "person-1",
		Title:       "Finish review packet",
		Status:      "completed",
		CompletedAt: &secondCompletedAt,
		CreatedAt:   now.Add(time.Minute),
		UpdatedAt:   now.Add(time.Minute),
	}

	require.NoError(t, goalRepo.InsertGoal(ctx, first))
	require.NoError(t, goalRepo.InsertGoal(ctx, second))

	listed, err := goalRepo.ListGoalsByPerson(ctx, "person-1")
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Equal(t, "goal-2", listed[0].ID)
	assert.Equal(t, "Alex Chen", listed[0].PersonName)
	assert.Equal(t, "goal-1", listed[1].ID)
	assert.Equal(t, "2026-04-10", listed[1].DueDate)

	got, err := goalRepo.GetGoal(ctx, "goal-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Alex Chen", got.PersonName)
	assert.Equal(t, "Own Q3 roadmap", got.Title)
	assert.Equal(t, "Draft and align the roadmap", got.Description)
	assert.Equal(t, "open", got.Status)
	assert.Nil(t, got.CompletedAt)

	completedAt := now.Add(24 * time.Hour)
	got.Status = "abandoned"
	got.CompletedAt = &completedAt
	got.UpdatedAt = completedAt

	require.NoError(t, goalRepo.UpdateGoal(ctx, got))

	updated, err := goalRepo.GetGoal(ctx, "goal-1")
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "abandoned", updated.Status)
	require.NotNil(t, updated.CompletedAt)
	assert.Equal(t, completedAt, updated.CompletedAt.UTC())
	assert.Equal(t, completedAt, updated.UpdatedAt.UTC())
}

func TestGoalRepo_GetGoal_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewGoalRepository(conn)

	goal, err := repo.GetGoal(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, goal)
}

func TestGoalRepo_ResolveGoalID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	goalRepo := db.NewGoalRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	seedGoalPeople(t, ctx, personRepo, now)

	require.NoError(t, goalRepo.InsertGoal(ctx, &db.Goal{
		ID:        "550e8400-e29b-41d4-a716-446655440000",
		PersonID:  "person-1",
		Title:     "Roadmap",
		Status:    "open",
		CreatedAt: now,
		UpdatedAt: now,
	}))
	require.NoError(t, goalRepo.InsertGoal(ctx, &db.Goal{
		ID:        "550e8400-e29b-41d4-a716-999999999999",
		PersonID:  "person-1",
		Title:     "Packet",
		Status:    "open",
		CreatedAt: now.Add(time.Minute),
		UpdatedAt: now.Add(time.Minute),
	}))

	fullID, err := goalRepo.ResolveGoalID(ctx, "550e8400-e29b-41d4-a716-446655440000")
	require.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", fullID)

	_, err = goalRepo.ResolveGoalID(ctx, "550e8400")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ambiguous")

	resolved, err := goalRepo.ResolveGoalID(ctx, "550e8400-e29b-41d4-a716-9999")
	require.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-999999999999", resolved)
}

func seedGoalPeople(
	t *testing.T,
	ctx context.Context,
	repo db.PersonRepository,
	now time.Time,
) {
	t.Helper()

	tests := []db.Person{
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
	}

	for _, person := range tests {
		person := person
		require.NoError(t, repo.InsertPerson(ctx, &person))
	}
}
