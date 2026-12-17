package web

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Compile-time assertion: *core.NoteService must satisfy the web.NoteServicer interface.
// This fails to compile if the method names or signatures are mismatched.
var _ NoteServicer = (*core.NoteService)(nil)

// ---------------------------------------------------------------------------
// Stub NoteServicer
// ---------------------------------------------------------------------------

type stubNoteService struct {
	notes []*core.NoteRecordView
	err   error
}

func (s *stubNoteService) ListPersonNotes(
	_ context.Context, personID string, params core.NoteFilterParams,
) ([]*core.NoteRecordView, error) {
	if s.err != nil {
		return nil, s.err
	}
	result := make([]*core.NoteRecordView, 0)
	for _, note := range s.notes {
		if params.Since != nil && note.CreatedAt.Before(*params.Since) {
			continue
		}
		if params.Until != nil && note.CreatedAt.After(*params.Until) {
			continue
		}
		if params.Category != "" && note.Category != params.Category {
			continue
		}
		if params.Visibility != "" && note.Visibility != params.Visibility {
			continue
		}
		result = append(result, note)
	}
	return result, nil
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

var (
	fixtureNote1 = &core.NoteRecordView{
		ID:         "note-001",
		PersonID:   "person-001",
		PersonName: "Alex Chen",
		Content:    "Great work on the release.",
		Category:   "win",
		Visibility: "private",
		Labels:     []string{},
		References: []string{},
		CreatedAt:  fixtureNow.Add(-10 * 24 * time.Hour),
		UpdatedAt:  fixtureNow.Add(-10 * 24 * time.Hour),
	}

	fixtureNote2 = &core.NoteRecordView{
		ID:         "note-002",
		PersonID:   "person-001",
		PersonName: "Alex Chen",
		Content:    "Missed deadline on task X.",
		Category:   "concern",
		Visibility: "private",
		Labels:     []string{},
		References: []string{},
		CreatedAt:  fixtureNow.Add(-5 * 24 * time.Hour),
		UpdatedAt:  fixtureNow.Add(-5 * 24 * time.Hour),
	}

	fixtureNote3 = &core.NoteRecordView{
		ID:         "note-003",
		PersonID:   "person-001",
		PersonName: "Alex Chen",
		Content:    "Good feedback in stand-up.",
		Category:   "observation",
		Visibility: "shareable",
		Labels:     []string{},
		References: []string{},
		CreatedAt:  fixtureNow.Add(-2 * 24 * time.Hour),
		UpdatedAt:  fixtureNow.Add(-2 * 24 * time.Hour),
	}
)

// ---------------------------------------------------------------------------
// Helpers to build a server for notes tests
// ---------------------------------------------------------------------------

func newTestNotesServer(
	people PersonServicer,
	notes NoteServicer,
) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.noteServicer = notes
	return srv
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons/{id}/notes
// ---------------------------------------------------------------------------

func TestAPI_GetNotes_ReturnsNotesList(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1, fixtureNote2, fixtureNote3},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 3)
}

func TestAPI_GetNotes_NotFound_Returns404(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestNotesServer(people, &stubNoteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/zzz-unknown/notes")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, body, "not_found")
}

func TestAPI_GetNotes_FilterByCategory(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1, fixtureNote2, fixtureNote3},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?category=win")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 1)
	assert.Equal(t, "win", got[0].Category)
}

func TestAPI_GetNotes_FilterByVisibility(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1, fixtureNote2, fixtureNote3},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?visibility=shareable")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 1)
	assert.Equal(t, "shareable", got[0].Visibility)
}

func TestAPI_GetNotes_FilterBySince(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1, fixtureNote2, fixtureNote3},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// since 7 days ago — should return note2 and note3 only
	since := fixtureNow.Add(-7 * 24 * time.Hour).UTC().Format(time.RFC3339)
	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?since="+since)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 2)
}

func TestAPI_GetNotes_FilterByUntil(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1, fixtureNote2, fixtureNote3},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// until 6 days ago — should return note1 only
	until := fixtureNow.Add(-6 * 24 * time.Hour).UTC().Format(time.RFC3339)
	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?until="+until)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 1)
	assert.Equal(t, "note-001", got[0].ID)
}

func TestAPI_GetNotes_InvalidSince_Returns400(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestNotesServer(people, &stubNoteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?since=not-a-date")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, body, "bad_request")
}

func TestAPI_GetNotes_InvalidUntil_Returns400(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestNotesServer(people, &stubNoteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?until=not-a-date")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, body, "bad_request")
}

func TestAPI_GetNotes_InvalidCategory_Returns400(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestNotesServer(people, &stubNoteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?category=invalid")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, body, "bad_request")
}

func TestAPI_GetNotes_InvalidVisibility_Returns400(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestNotesServer(people, &stubNoteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?visibility=public")
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, body, "bad_request")
}

func TestAPI_GetNotes_ServiceError_Returns500(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{err: assert.AnError}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

func TestAPI_GetNotes_MethodNotAllowed(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestNotesServer(people, &stubNoteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		baseURL+"/api/persons/person-001/notes", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestAPI_GetNotes_PrefixResolution(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// "person-0" is a prefix of "person-001"
	resp, body := fetchRoute(t, baseURL+"/api/persons/person-0/notes")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 1)
}

func TestAPI_GetNotes_FilterCombination_CategoryAndVisibility(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	notes := &stubNoteService{
		notes: []*core.NoteRecordView{fixtureNote1, fixtureNote2, fixtureNote3},
	}
	srv := newTestNotesServer(people, notes)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// Only note3 is both observation+shareable
	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/notes?category=observation&visibility=shareable")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 1)
	assert.Equal(t, "note-003", got[0].ID)
}
