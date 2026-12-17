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

// ---------------------------------------------------------------------------
// Stub PrepServicer
// ---------------------------------------------------------------------------

type stubPrepService struct {
	view *core.PrepView
	err  error
}

func (s *stubPrepService) PrepPerson(
	_ context.Context, personID string,
) (*core.PrepView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.view, nil
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

var fixturePrepView = &core.PrepView{
	Person:       fixtureReport,
	Relationship: "report",
	Sections: []core.PrepSection{
		core.PrepSectionPersonalContext,
		core.PrepSectionTopics,
		core.PrepSectionLastMeeting,
		core.PrepSectionGoals,
		core.PrepSectionGrowth,
		core.PrepSectionActions,
	},
	Goals:            []core.GoalEntry{},
	Actions:          []core.ActionEntry{},
	Growth:           fixtureGrowthProfileEmpty,
	RecentNotes:      []*core.NoteRecordView{},
	RecentNotesSince: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestPrepServer(
	people PersonServicer,
	prep PrepServicer,
) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.prepServicer = prep
	return srv
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons/{id}/prep
// ---------------------------------------------------------------------------

func TestAPI_GetPrep_ReturnsPrepView(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	prep := &stubPrepService{view: fixturePrepView}
	srv := newTestPrepServer(people, prep)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/prep")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.PrepView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "Alex Chen", got.Person.Name)
	assert.Equal(t, "report", got.Relationship)
	assert.NotEmpty(t, got.Sections)
}

func TestAPI_GetPrep_NotFound_Returns404(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestPrepServer(people, &stubPrepService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/zzz-unknown/prep")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, body, "not_found")
}

func TestAPI_GetPrep_ServiceError_Returns500(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	prep := &stubPrepService{err: assert.AnError}
	srv := newTestPrepServer(people, prep)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/prep")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

func TestAPI_GetPrep_MethodNotAllowed(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestPrepServer(people, &stubPrepService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		baseURL+"/api/persons/person-001/prep", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestAPI_GetPrep_PrefixResolution(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	prep := &stubPrepService{view: fixturePrepView}
	srv := newTestPrepServer(people, prep)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, _ := fetchRoute(t, baseURL+"/api/persons/person-0/prep")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestAPI_GetPrep_ParityWithPrepView asserts that the JSON from the prep
// endpoint round-trips to the exact same PrepView shape used by
// whet prep <person> --json.
func TestAPI_GetPrep_ParityWithPrepView(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	view := fixturePrepView
	prep := &stubPrepService{view: view}
	srv := newTestPrepServer(people, prep)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// Marshal the source view (what whet prep <person> --json would produce).
	wantBytes, err := json.Marshal(view)
	require.NoError(t, err)

	_, gotBody := fetchRoute(t, baseURL+"/api/persons/person-001/prep")

	var want, got map[string]any
	require.NoError(t, json.Unmarshal(wantBytes, &want))
	require.NoError(t, json.Unmarshal([]byte(gotBody), &got))
	assert.Equal(t, want, got)
}
