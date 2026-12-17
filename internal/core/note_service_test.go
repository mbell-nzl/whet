package core_test

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newNoteService(t *testing.T) (*core.NoteService, *core.PersonService) {
	t.Helper()
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	return core.NewNoteService(personRepo, db.NewNoteRepository(conn), nil),
		core.NewPersonService(personRepo)
}

func newNoteServiceWithInitiatives(t *testing.T) (*core.NoteService, *core.PersonService, *core.InitiativeService) {
	t.Helper()
	conn := testutil.NewTestDB(t)
	personRepo := db.NewPersonRepository(conn)
	initiativeRepo := db.NewInitiativeRepository(conn)
	initiativeSvc := core.NewInitiativeService(personRepo, initiativeRepo)
	return core.NewNoteService(personRepo, db.NewNoteRepository(conn), initiativeSvc),
		core.NewPersonService(personRepo),
		initiativeSvc
}

func TestNoteService_AddListViewAndRecentNotes(t *testing.T) {
	svc, personSvc := newNoteService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	first, err := svc.AddNote(ctx, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Strong launch leadership",
		Category:   "follow-up",
		Visibility: "shareable",
		Labels:     []string{" promo", " q2 ", "launch "},
		References: []string{" https://example.com/a ", "https://example.com/b "},
	})
	require.NoError(t, err)
	assert.Equal(t, "Alex Chen", first.Person.Name)
	assert.Equal(t, "follow_up", first.Note.Category)
	assert.Equal(t, "shareable", first.Note.Visibility)
	assert.Equal(t, []string{"promo", "q2", "launch"}, first.Note.Labels)
	assert.Equal(t, []string{"https://example.com/a", "https://example.com/b"}, first.Note.References)

	time.Sleep(time.Millisecond)
	_, err = svc.AddNote(ctx, core.AddNoteInput{
		PersonRef: "self",
		Content:   "Drafted my promotion packet outline",
	})
	require.NoError(t, err)

	time.Sleep(time.Millisecond)
	second, err := svc.AddNote(ctx, core.AddNoteInput{
		PersonRef: "alex",
		Content:   "Quick follow-up after the demo",
	})
	require.NoError(t, err)

	view, err := svc.ViewNote(ctx, first.Note.ID)
	require.NoError(t, err)
	assert.Equal(t, first.Note.ID, view.Note.ID)
	assert.Equal(t, []string{"promo", "q2", "launch"}, view.Note.Labels)
	assert.Equal(t, []string{"https://example.com/a", "https://example.com/b"}, view.Note.References)

	list, err := svc.LoadPersonNotesView(ctx, "alex")
	require.NoError(t, err)
	require.Len(t, list.Notes, 2)
	assert.Equal(t, second.Note.ID, list.Notes[0].ID)
	assert.Equal(t, first.Note.ID, list.Notes[1].ID)

	recent, err := svc.LoadRecentNotesForPerson(ctx, list.Person.ID, 1)
	require.NoError(t, err)
	require.Len(t, recent, 1)
	assert.Equal(t, second.Note.ID, recent[0].ID)
}

func TestNoteService_ViewNote_ResolvesShortID(t *testing.T) {
	svc, personSvc := newNoteService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	created, err := svc.AddNote(ctx, core.AddNoteInput{
		PersonRef: "alex",
		Content:   "Strong launch leadership",
	})
	require.NoError(t, err)

	view, err := svc.ViewNote(ctx, created.Note.ID[:8])
	require.NoError(t, err)
	assert.Equal(t, created.Note.ID, view.Note.ID)
}

func TestNoteService_AddNoteValidation(t *testing.T) {
	svc, personSvc := newNoteService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)

	tests := []struct {
		name    string
		input   core.AddNoteInput
		wantErr string
	}{
		{
			name: "missing content",
			input: core.AddNoteInput{
				PersonRef: "self",
				Content:   "   ",
			},
			wantErr: "content is required",
		},
		{
			name: "invalid category",
			input: core.AddNoteInput{
				PersonRef: "self",
				Content:   "hello",
				Category:  "praise",
			},
			wantErr: "invalid category",
		},
		{
			name: "invalid visibility",
			input: core.AddNoteInput{
				PersonRef:  "self",
				Content:    "hello",
				Visibility: "public",
			},
			wantErr: "invalid visibility",
		},
		{
			name: "blank reference",
			input: core.AddNoteInput{
				PersonRef:  "self",
				Content:    "hello",
				References: []string{"   "},
			},
			wantErr: "reference URL is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := svc.AddNote(ctx, tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestNoteService_AddNote_UsesProvidedCreatedAt(t *testing.T) {
	svc, personSvc := newNoteService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)

	createdAt := time.Date(2025, time.March, 15, 9, 30, 0, 0, time.UTC)
	result, err := svc.AddNote(ctx, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Imported historical note",
		CreatedAt:  &createdAt,
		Category:   "observation",
		Visibility: "private",
	})
	require.NoError(t, err)
	assert.Equal(t, createdAt, result.Note.CreatedAt)
	assert.Equal(t, createdAt, result.Note.UpdatedAt)

	view, err := svc.ViewNote(ctx, result.Note.ID)
	require.NoError(t, err)
	assert.Equal(t, createdAt, view.Note.CreatedAt)
	assert.Equal(t, createdAt, view.Note.UpdatedAt)
}

func TestNoteService_SearchNotes(t *testing.T) {
	svc, personSvc := newNoteService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Carter"})
	require.NoError(t, err)

	_, err = svc.AddNote(ctx, core.AddNoteInput{
		PersonRef:  "alex chen",
		Content:    "Launch prep is back on track",
		Category:   "win",
		Visibility: "shareable",
		Labels:     []string{"promo"},
	})
	require.NoError(t, err)
	_, err = svc.AddNote(ctx, core.AddNoteInput{
		PersonRef: "self",
		Content:   "Launch deck needs edits",
		Labels:    []string{"draft"},
	})
	require.NoError(t, err)

	t.Run("search by self and filters", func(t *testing.T) {
		result, err := svc.SearchNotes(ctx, core.SearchNotesInput{
			Query:     "launch",
			PersonRef: "self",
			Label:     "draft",
		})
		require.NoError(t, err)
		require.Len(t, result.Notes, 1)
		assert.Equal(t, "Test User", result.Filters.PersonName)
		assert.Equal(t, "launch", result.Filters.Query)
		assert.Equal(t, "draft", result.Filters.Label)
	})

	t.Run("ambiguous person", func(t *testing.T) {
		_, err := svc.SearchNotes(ctx, core.SearchNotesInput{PersonRef: "alex"})
		require.Error(t, err)
		var resolutionErr *core.PersonResolutionError
		require.ErrorAs(t, err, &resolutionErr)
		assert.Equal(t, core.PersonResolutionAmbiguous, resolutionErr.Kind)
	})

	t.Run("missing query and filters", func(t *testing.T) {
		_, err := svc.SearchNotes(ctx, core.SearchNotesInput{})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "search query or at least one filter is required")
	})
}

func TestNoteService_AddInitiativeNote_FanOutToPersons(t *testing.T) {
	noteSvc, personSvc, initiativeSvc := newNoteServiceWithInitiatives(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jordan Kim"})
	require.NoError(t, err)

	created, err := initiativeSvc.CreateInitiative(ctx, core.CreateInitiativeInput{
		Title:      "Payments migration",
		PersonRefs: []string{"alex", "jordan"},
	})
	require.NoError(t, err)
	initiativeID := created.Initiative.ID

	result, err := noteSvc.AddNote(ctx, core.AddNoteInput{
		InitiativeRef: initiativeID,
		Content:       "Architecture decision captured",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Architecture decision captured", result.Note.Content)

	// Note must be accessible via both linked persons
	alexPerson, err := personSvc.ResolvePerson(ctx, "alex")
	require.NoError(t, err)
	alexNotes, err := noteSvc.LoadPersonNotesView(ctx, "alex")
	require.NoError(t, err)
	require.Len(t, alexNotes.Notes, 1, "alex should have 1 note")
	_ = alexPerson

	jordanNotes, err := noteSvc.LoadPersonNotesView(ctx, "jordan")
	require.NoError(t, err)
	require.Len(t, jordanNotes.Notes, 1, "jordan should have 1 note")
}

func TestNoteService_AddNote_RequiresPersonOrInitiative(t *testing.T) {
	noteSvc, personSvc, _ := newNoteServiceWithInitiatives(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)

	_, err = noteSvc.AddNote(ctx, core.AddNoteInput{
		Content: "No association",
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "person or initiative is required")
}

func TestNoteService_ListPersonNotes_CanonicalFilterAware(t *testing.T) {
	// This test exercises the canonical id-based, filter-aware ListPersonNotes method
	// that satisfies the web.NoteServicer interface.
	svc, personSvc := newNoteService(t)
	ctx := context.Background()

	_, err := personSvc.CreateSelf(ctx, "Test User")
	require.NoError(t, err)
	alex, err := personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Alex Chen"})
	require.NoError(t, err)
	_, err = personSvc.CreatePerson(ctx, core.CreatePersonInput{Name: "Jordan Kim"})
	require.NoError(t, err)

	// Seed two notes for Alex: one observation/private, one win/shareable.
	_, err = svc.AddNote(ctx, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Solid technical design doc",
		Category:   "observation",
		Visibility: "private",
	})
	require.NoError(t, err)

	_, err = svc.AddNote(ctx, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Shipped the feature on time",
		Category:   "win",
		Visibility: "shareable",
	})
	require.NoError(t, err)

	// Seed one note for Jordan to confirm personID filter isolates results.
	_, err = svc.AddNote(ctx, core.AddNoteInput{
		PersonRef: "jordan",
		Content:   "Jordan note — must not appear in Alex results",
	})
	require.NoError(t, err)

	alexID := alex.ID

	t.Run("no filters returns all alex notes", func(t *testing.T) {
		notes, err := svc.ListPersonNotes(ctx, alexID, core.NoteFilterParams{})
		require.NoError(t, err)
		assert.Len(t, notes, 2)
	})

	t.Run("category filter observation", func(t *testing.T) {
		notes, err := svc.ListPersonNotes(ctx, alexID, core.NoteFilterParams{
			Category: "observation",
		})
		require.NoError(t, err)
		require.Len(t, notes, 1)
		assert.Equal(t, "observation", notes[0].Category)
	})

	t.Run("visibility filter private", func(t *testing.T) {
		notes, err := svc.ListPersonNotes(ctx, alexID, core.NoteFilterParams{
			Visibility: "private",
		})
		require.NoError(t, err)
		require.Len(t, notes, 1)
		assert.Equal(t, "private", notes[0].Visibility)
	})
}
