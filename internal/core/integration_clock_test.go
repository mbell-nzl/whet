//go:build integration

package core_test

import (
	"context"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestGoalService_ListGoals_UsesAucklandLocalDayBoundary pins the NZST
// midnight regression: the old UTC-normalising clock treated local yesterday
// as "today" at 12:05 AM Auckland time, so this goal landed in due_soon rather
// than overdue.
func TestGoalService_ListGoals_UsesAucklandLocalDayBoundary(t *testing.T) {
	auckland := loadIntegrationClockLocation(t, "Pacific/Auckland")
	priorLocal := time.Local
	time.Local = auckland
	t.Cleanup(func() { time.Local = priorLocal })

	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	goalRepo := db.NewGoalRepository(conn)
	svc := core.NewGoalService(personRepo, goalRepo)
	ctx := context.Background()

	now := time.Date(2026, 7, 12, 0, 5, 0, 0, auckland)
	seedIntegrationClockPerson(t, ctx, personRepo, now)
	require.NoError(t, goalRepo.InsertGoal(ctx, &db.Goal{
		ID:        "goal-auckland-yesterday",
		PersonID:  "person-1",
		Title:     "Yesterday in Auckland",
		Status:    "open",
		DueDate:   now.AddDate(0, 0, -1).Format("2006-01-02"),
		CreatedAt: now,
		UpdatedAt: now,
	}))

	view, err := svc.ListGoals(ctx, "alex", now)
	require.NoError(t, err)
	require.Len(t, view.Goals, 1)
	assert.Equal(t, core.DueStateOverdue, view.Goals[0].DueState)
}

func loadIntegrationClockLocation(t *testing.T, name string) *time.Location {
	t.Helper()

	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	return loc
}

func seedIntegrationClockPerson(
	t *testing.T,
	ctx context.Context,
	repo db.PersonRepository,
	now time.Time,
) {
	t.Helper()

	require.NoError(t, repo.InsertPerson(ctx, &db.Person{
		ID:           "self-1",
		Name:         "Test User",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
	require.NoError(t, repo.InsertPerson(ctx, &db.Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
}
