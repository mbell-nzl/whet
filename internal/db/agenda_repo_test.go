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

func TestAgendaRepo_InsertListGetResolveAndUpdate(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	agendaRepo := db.NewAgendaRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 3, 9, 0, 0, 0, time.UTC)

	seedAgendaPeople(t, ctx, personRepo, now)

	openItem := &db.AgendaItem{
		ID:        "550e8400-e29b-41d4-a716-446655440000",
		PersonID:  "person-1",
		Content:   "Ask about promotion path",
		Status:    "open",
		CreatedAt: now,
		UpdatedAt: now,
	}
	deferredItem := &db.AgendaItem{
		ID:        "11111111-e29b-41d4-a716-446655440000",
		PersonID:  "person-1",
		Content:   "Follow up on project staffing",
		Status:    "deferred",
		CreatedAt: now.Add(time.Minute),
		UpdatedAt: now.Add(time.Minute),
	}
	raisedItem := &db.AgendaItem{
		ID:        "22222222-e29b-41d4-a716-446655440000",
		PersonID:  "person-1",
		Content:   "Discuss PTO plan",
		Status:    "raised",
		CreatedAt: now.Add(2 * time.Minute),
		UpdatedAt: now.Add(2 * time.Minute),
	}

	require.NoError(t, agendaRepo.InsertAgendaItem(ctx, openItem))
	require.NoError(t, agendaRepo.InsertAgendaItem(ctx, deferredItem))
	require.NoError(t, agendaRepo.InsertAgendaItem(ctx, raisedItem))

	items, err := agendaRepo.ListOpenAndDeferredAgendaItems(ctx, "person-1")
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, openItem.ID, items[0].ID)
	assert.Equal(t, "Alex Chen", items[0].PersonName)
	assert.Equal(t, deferredItem.ID, items[1].ID)
	assert.Equal(t, "deferred", items[1].Status)

	got, err := agendaRepo.GetAgendaItem(ctx, deferredItem.ID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Follow up on project staffing", got.Content)
	assert.Equal(t, "Alex Chen", got.PersonName)

	resolved, err := agendaRepo.ResolveAgendaItemID(ctx, "11111111")
	require.NoError(t, err)
	assert.Equal(t, deferredItem.ID, resolved)

	got.Status = "raised"
	got.UpdatedAt = now.Add(3 * time.Minute)
	require.NoError(t, agendaRepo.UpdateAgendaItem(ctx, got))

	items, err = agendaRepo.ListOpenAndDeferredAgendaItems(ctx, "person-1")
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, openItem.ID, items[0].ID)
}

func TestAgendaRepo_GetAgendaItem_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewAgendaRepository(conn)

	item, err := repo.GetAgendaItem(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, item)
}

func seedAgendaPeople(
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
	}

	for _, person := range people {
		person := person
		require.NoError(t, repo.InsertPerson(ctx, &person))
	}
}
