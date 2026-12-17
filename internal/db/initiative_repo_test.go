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

func TestInitiativeRepo_InsertAndGet(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	initiative := &db.Initiative{
		ID:          "init-1",
		Title:       "Payments migration",
		Description: "Migrate to new payments provider",
		Status:      "active",
		StartDate:   "2026-03-01",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	require.NoError(t, repo.InsertInitiative(ctx, initiative))

	got, err := repo.GetInitiative(ctx, "init-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "init-1", got.ID)
	assert.Equal(t, "Payments migration", got.Title)
	assert.Equal(t, "Migrate to new payments provider", got.Description)
	assert.Equal(t, "active", got.Status)
	assert.Equal(t, "2026-03-01", got.StartDate)
	assert.Empty(t, got.EndDate)
}

func TestInitiativeRepo_GetInitiative_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewInitiativeRepository(conn)

	got, err := repo.GetInitiative(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestInitiativeRepo_UpdateInitiative(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	initiative := &db.Initiative{
		ID:        "init-2",
		Title:     "Plan A",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	require.NoError(t, repo.InsertInitiative(ctx, initiative))

	later := now.Add(time.Hour)
	initiative.Status = "completed"
	initiative.EndDate = "2026-04-01"
	initiative.UpdatedAt = later
	require.NoError(t, repo.UpdateInitiative(ctx, initiative))

	got, err := repo.GetInitiative(ctx, "init-2")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "completed", got.Status)
	assert.Equal(t, "2026-04-01", got.EndDate)
}

func TestInitiativeRepo_LinkAndListPersons(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	seedPerson := func(id, name string) {
		t.Helper()
		require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
			ID:           id,
			Name:         name,
			Relationship: "report",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		}))
	}
	seedPerson("person-1", "Alex Chen")
	seedPerson("person-2", "Jordan Kim")

	initiative := &db.Initiative{
		ID:        "init-3",
		Title:     "Big Project",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}
	require.NoError(t, repo.InsertInitiative(ctx, initiative))

	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-3", "person-1"))
	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-3", "person-2"))

	persons, err := repo.ListPersonsForInitiative(ctx, "init-3")
	require.NoError(t, err)
	require.Len(t, persons, 2)
	names := []string{persons[0].Name, persons[1].Name}
	assert.Contains(t, names, "Alex Chen")
	assert.Contains(t, names, "Jordan Kim")
}

func TestInitiativeRepo_LinkInitiativeToPerson_DuplicateIsNoOp(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-dup",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
	require.NoError(t, repo.InsertInitiative(ctx, &db.Initiative{
		ID:        "init-dup",
		Title:     "Dup Test",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}))

	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-dup", "person-dup"))
	// Second link to same person must not error
	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-dup", "person-dup"))

	persons, err := repo.ListPersonsForInitiative(ctx, "init-dup")
	require.NoError(t, err)
	assert.Len(t, persons, 1)
}

func TestInitiativeRepo_ListInitiatives(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-list",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-list-2",
		Name:         "Jordan Kim",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	init1 := &db.Initiative{ID: "init-list-1", Title: "A active", Status: "active", CreatedAt: now, UpdatedAt: now}
	init2 := &db.Initiative{ID: "init-list-2", Title: "B completed", Status: "completed", CreatedAt: now, UpdatedAt: now}
	init3 := &db.Initiative{
		ID: "init-list-3", Title: "C active unlinked", Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	require.NoError(t, repo.InsertInitiative(ctx, init1))
	require.NoError(t, repo.InsertInitiative(ctx, init2))
	require.NoError(t, repo.InsertInitiative(ctx, init3))
	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-list-1", "person-list"))
	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-list-2", "person-list"))

	t.Run("list all", func(t *testing.T) {
		initiatives, err := repo.ListInitiatives(ctx, "")
		require.NoError(t, err)
		require.Len(t, initiatives, 3)
	})

	t.Run("filter by person", func(t *testing.T) {
		initiatives, err := repo.ListInitiatives(ctx, "person-list")
		require.NoError(t, err)
		require.Len(t, initiatives, 2)
		ids := []string{initiatives[0].ID, initiatives[1].ID}
		assert.Contains(t, ids, "init-list-1")
		assert.Contains(t, ids, "init-list-2")
	})

	t.Run("filter by person with no initiatives", func(t *testing.T) {
		initiatives, err := repo.ListInitiatives(ctx, "person-list-2")
		require.NoError(t, err)
		assert.Empty(t, initiatives)
	})
}

func TestInitiativeRepo_ListInitiativesForPerson(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-view",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	init1 := &db.Initiative{ID: "init-view-1", Title: "Active one", Status: "active", CreatedAt: now, UpdatedAt: now}
	init2 := &db.Initiative{ID: "init-view-2", Title: "Completed one", Status: "completed", CreatedAt: now, UpdatedAt: now}
	require.NoError(t, repo.InsertInitiative(ctx, init1))
	require.NoError(t, repo.InsertInitiative(ctx, init2))
	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-view-1", "person-view"))
	require.NoError(t, repo.LinkInitiativeToPerson(ctx, "init-view-2", "person-view"))

	initiatives, err := repo.ListInitiativesForPerson(ctx, "person-view")
	require.NoError(t, err)
	require.Len(t, initiatives, 2)
}

func TestInitiativeRepo_ResolveInitiativeID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewInitiativeRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, repo.InsertInitiative(ctx, &db.Initiative{
		ID:        "550e8400-e29b-41d4-a716-446655440000",
		Title:     "Payments migration",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}))

	resolved, err := repo.ResolveInitiativeID(ctx, "550e8400")
	require.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", resolved)
}
