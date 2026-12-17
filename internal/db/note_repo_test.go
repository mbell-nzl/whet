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

func TestNoteRepo_InsertGetAndListPersonNotes(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	noteRepo := db.NewNoteRepository(conn)
	ctx := context.Background()

	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "self-1",
		Name:         "Test User",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	first := &db.Note{
		ID:         "note-1",
		Content:    "Strong launch leadership",
		Category:   "follow_up",
		Visibility: "shareable",
		Labels:     []string{"promo", "q2", "launch"},
		References: []string{"https://example.com/a", "https://example.com/b"},
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	second := &db.Note{
		ID:         "note-2",
		Content:    "Quick follow-up after the demo",
		Visibility: "private",
		CreatedAt:  now.Add(time.Minute),
		UpdatedAt:  now.Add(time.Minute),
	}

	require.NoError(t, noteRepo.InsertPersonNote(ctx, first, "person-1"))
	require.NoError(t, noteRepo.InsertPersonNote(ctx, second, "person-1"))

	got, err := noteRepo.GetNote(ctx, "note-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Strong launch leadership", got.Content)
	assert.Equal(t, "follow_up", got.Category)
	assert.Equal(t, "shareable", got.Visibility)
	assert.Equal(t, "person-1", got.PersonID)
	assert.Equal(t, "Alex Chen", got.PersonName)
	assert.Equal(t, []string{"promo", "q2", "launch"}, got.Labels)
	assert.Equal(t, []string{"https://example.com/a", "https://example.com/b"}, got.References)

	notes, err := noteRepo.ListNotesByPerson(ctx, "person-1")
	require.NoError(t, err)
	require.Len(t, notes, 2)
	assert.Equal(t, "note-2", notes[0].ID)
	assert.Equal(t, "note-1", notes[1].ID)
	assert.Equal(t, []string{"promo", "q2", "launch"}, notes[1].Labels)
	assert.Equal(t, []string{"https://example.com/a", "https://example.com/b"}, notes[1].References)
}

func TestNoteRepo_GetNote_NotFound(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewNoteRepository(conn)

	note, err := repo.GetNote(context.Background(), "missing")
	require.NoError(t, err)
	assert.Nil(t, note)
}

func TestNoteRepo_ListNotesByPerson_Empty(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	repo := db.NewNoteRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-empty",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))

	notes, err := repo.ListNotesByPerson(ctx, "person-empty")
	require.NoError(t, err)
	assert.Empty(t, notes)
}

func TestNoteRepo_InsertInitiativeNote(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	initRepo := db.NewInitiativeRepository(conn)
	noteRepo := db.NewNoteRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-init-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
	require.NoError(t, initRepo.InsertInitiative(ctx, &db.Initiative{
		ID:        "initiative-1",
		Title:     "Big Project",
		Status:    "active",
		CreatedAt: now,
		UpdatedAt: now,
	}))
	require.NoError(t, initRepo.LinkInitiativeToPerson(ctx, "initiative-1", "person-init-1"))

	note := &db.Note{
		ID:         "note-init-1",
		Content:    "Architecture decision captured",
		Visibility: "private",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	require.NoError(t, noteRepo.InsertInitiativeNote(ctx, note, "initiative-1", []string{"person-init-1"}))

	got, err := noteRepo.GetNote(ctx, "note-init-1")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, "Architecture decision captured", got.Content)

	// Note is accessible via person listing
	notes, err := noteRepo.ListNotesByPerson(ctx, "person-init-1")
	require.NoError(t, err)
	require.Len(t, notes, 1)
	assert.Equal(t, "note-init-1", notes[0].ID)
}

func TestNoteRepo_SearchNotes(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	noteRepo := db.NewNoteRepository(conn)
	ctx := context.Background()
	base := time.Date(2026, 1, 15, 9, 0, 0, 0, time.UTC)

	seedPerson := func(id, name string) {
		t.Helper()
		require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
			ID:           id,
			Name:         name,
			Relationship: "report",
			Status:       "active",
			CreatedAt:    base,
			UpdatedAt:    base,
		}))
	}
	seedNote := func(note *db.Note, personID string) {
		t.Helper()
		require.NoError(t, noteRepo.InsertPersonNote(ctx, note, personID))
	}

	seedPerson("person-1", "Alex Chen")
	seedPerson("person-2", "Taylor Kim")

	seedNote(&db.Note{
		ID:         "note-1",
		Content:    "Launch prep is back on track",
		Category:   "win",
		Visibility: "shareable",
		Labels:     []string{"promo", "launch"},
		CreatedAt:  base,
		UpdatedAt:  base,
	}, "person-1")
	seedNote(&db.Note{
		ID:         "note-2",
		Content:    "Launch follow-up with customer feedback",
		Category:   "feedback",
		Visibility: "private",
		Labels:     []string{"launch"},
		CreatedAt:  base.Add(48 * time.Hour),
		UpdatedAt:  base.Add(48 * time.Hour),
	}, "person-2")
	seedNote(&db.Note{
		ID:         "note-3",
		Content:    "Promo packet reviewed by Alex",
		Category:   "win",
		Visibility: "shareable",
		Labels:     []string{"promo"},
		CreatedAt:  base.Add(24 * time.Hour),
		UpdatedAt:  base.Add(24 * time.Hour),
	}, "person-1")

	tests := []struct {
		name     string
		params   db.NoteSearchParams
		wantIDs  []string
		wantName string
	}{
		{
			name: "fts query",
			params: db.NoteSearchParams{
				Query: "launch",
			},
			wantIDs: []string{"note-2", "note-1"},
		},
		{
			name: "filter only date range",
			params: db.NoteSearchParams{
				From: time.Date(2026, 1, 16, 0, 0, 0, 0, time.UTC),
				To:   time.Date(2026, 1, 16, 23, 59, 59, 0, time.UTC),
			},
			wantIDs:  []string{"note-3"},
			wantName: "Alex Chen",
		},
		{
			name: "combined filters",
			params: db.NoteSearchParams{
				PersonID:   "person-1",
				Label:      "promo",
				Category:   "win",
				Visibility: "shareable",
			},
			wantIDs:  []string{"note-3", "note-1"},
			wantName: "Alex Chen",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			notes, err := noteRepo.SearchNotes(ctx, tc.params)
			require.NoError(t, err)
			require.Len(t, notes, len(tc.wantIDs))
			for i, wantID := range tc.wantIDs {
				assert.Equal(t, wantID, notes[i].ID)
			}
			if tc.wantName != "" {
				assert.Equal(t, tc.wantName, notes[0].PersonName)
			}
		})
	}
}

func TestNoteRepo_ResolveNoteID(t *testing.T) {
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	noteRepo := db.NewNoteRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

	require.NoError(t, personRepo.InsertPerson(ctx, &db.Person{
		ID:           "person-1",
		Name:         "Alex Chen",
		Relationship: "report",
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}))
	require.NoError(t, noteRepo.InsertPersonNote(ctx, &db.Note{
		ID:         "550e8400-e29b-41d4-a716-446655440000",
		Content:    "Strong launch leadership",
		Visibility: "private",
		CreatedAt:  now,
		UpdatedAt:  now,
	}, "person-1"))

	resolved, err := noteRepo.ResolveNoteID(ctx, "550e8400")
	require.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", resolved)
}
