package web

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Fixture helpers
// ---------------------------------------------------------------------------

func fixedTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func ptrTime(t time.Time) *time.Time { return &t }
func ptrInt(n int) *int              { return &n }

var (
	fixtureNow = fixedTime("2026-05-01T09:00:00Z")

	fixtureSelf = &core.PersonRecordView{
		ID:           "self-001",
		Name:         "Test User",
		Relationship: "self",
		Status:       "active",
		CreatedAt:    fixtureNow.Add(-365 * 24 * time.Hour),
		UpdatedAt:    fixtureNow.Add(-1 * 24 * time.Hour),
	}

	fixtureReport = &core.PersonRecordView{
		ID:                 "person-001",
		Name:               "Alex Chen",
		Role:               "Software Engineer",
		Level:              "L4",
		Relationship:       "report",
		Status:             "active",
		NextMeetingAt:      ptrTime(fixtureNow.Add(2 * 24 * time.Hour)),
		MeetingCadenceDays: ptrInt(14),
		CreatedAt:          fixtureNow.Add(-90 * 24 * time.Hour),
		UpdatedAt:          fixtureNow.Add(-5 * 24 * time.Hour),
	}

	fixturePeer = &core.PersonRecordView{
		ID:           "person-002",
		Name:         "Morgan Lee",
		Relationship: "peer",
		Status:       "active",
		CreatedAt:    fixtureNow.Add(-60 * 24 * time.Hour),
		UpdatedAt:    fixtureNow.Add(-3 * 24 * time.Hour),
	}
)

// ---------------------------------------------------------------------------
// Stub services
// ---------------------------------------------------------------------------

type stubPersonService struct {
	persons  []*core.PersonRecordView
	profiles map[string]*core.PersonProfileView
	err      error
}

func (s *stubPersonService) ListPersonSummaries(_ context.Context) ([]*core.PersonRecordView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.persons, nil
}

func (s *stubPersonService) GetPersonProfile(_ context.Context, personID string) (*core.PersonProfileView, error) {
	if s.err != nil {
		return nil, s.err
	}
	p, ok := s.profiles[personID]
	if !ok {
		return nil, nil
	}
	return p, nil
}

func (s *stubPersonService) ResolvePersonID(_ context.Context, ref string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	// Accept exact ID or prefix match against fixture persons
	for _, p := range s.persons {
		if p.ID == ref || strings.HasPrefix(p.ID, ref) || strings.EqualFold(p.Name, ref) {
			return p.ID, nil
		}
	}
	// Also check profiles map keys
	for id := range s.profiles {
		if id == ref || strings.HasPrefix(id, ref) {
			return id, nil
		}
	}
	return "", &core.PersonResolutionError{
		Kind:  core.PersonResolutionNotFound,
		Query: ref,
	}
}

type stubStatusService struct {
	view *core.StatusView
	err  error
}

func (s *stubStatusService) BuildStatus(_ context.Context) (*core.StatusView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.view, nil
}

// ---------------------------------------------------------------------------
// newTestAPIServer builds a Server wired with stub services.
// ---------------------------------------------------------------------------

func newTestAPIServer(people PersonServicer, status StatusServicer) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = status
	return srv
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons
// ---------------------------------------------------------------------------

func TestAPI_GetPersons_ReturnsJSONArray(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport, fixturePeer},
	}
	srv := newTestAPIServer(people, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got []*core.PersonRecordView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Len(t, got, 2)
	assert.Equal(t, "Alex Chen", got[0].Name)
	assert.Equal(t, "Morgan Lee", got[1].Name)
}

func TestAPI_GetPersons_MethodNotAllowed(t *testing.T) {
	srv := newTestAPIServer(&stubPersonService{}, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, baseURL+"/api/persons", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("Allow"))
}

func TestAPI_GetPersons_ServiceError_Returns500(t *testing.T) {
	srv := newTestAPIServer(
		&stubPersonService{err: assert.AnError},
		&stubStatusService{view: &core.StatusView{}},
	)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons/{id}
// ---------------------------------------------------------------------------

func TestAPI_GetPersonByID_ReturnsProfile(t *testing.T) {
	profile := &core.PersonProfileView{
		Person:           fixtureReport,
		OpenGoalsCount:   2,
		OpenActionsCount: 1,
	}
	people := &stubPersonService{
		persons:  []*core.PersonRecordView{fixtureReport},
		profiles: map[string]*core.PersonProfileView{"person-001": profile},
	}
	srv := newTestAPIServer(people, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.PersonProfileView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "Alex Chen", got.Person.Name)
	assert.Equal(t, 2, got.OpenGoalsCount)
}

func TestAPI_GetPersonByID_PrefixResolution(t *testing.T) {
	profile := &core.PersonProfileView{Person: fixtureReport}
	people := &stubPersonService{
		persons:  []*core.PersonRecordView{fixtureReport},
		profiles: map[string]*core.PersonProfileView{"person-001": profile},
	}
	srv := newTestAPIServer(people, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// "person-0" is a prefix of "person-001"
	resp, body := fetchRoute(t, baseURL+"/api/persons/person-0")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got core.PersonProfileView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "Alex Chen", got.Person.Name)
}

func TestAPI_GetPersonByID_NotFound_Returns404(t *testing.T) {
	people := &stubPersonService{
		persons:  []*core.PersonRecordView{fixtureReport},
		profiles: map[string]*core.PersonProfileView{},
	}
	srv := newTestAPIServer(people, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/zzz-unknown")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, body, "not_found")
}

func TestAPI_GetPersonByID_EmptyID_Returns400(t *testing.T) {
	// Empty segment after /api/persons/ would route to list endpoint instead.
	// A whitespace-only path segment triggers 400. Use path with only spaces
	// via an explicit request to test malformed id path.
	srv := newTestAPIServer(&stubPersonService{}, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		baseURL+"/api/persons/%20", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAPI_GetPersonByID_MethodNotAllowed(t *testing.T) {
	srv := newTestAPIServer(&stubPersonService{}, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete,
		baseURL+"/api/persons/person-001", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("Allow"))
}

// ---------------------------------------------------------------------------
// Tests: GET /api/status
// ---------------------------------------------------------------------------

func TestAPI_GetStatus_ReturnsStatusView(t *testing.T) {
	view := &core.StatusView{
		GeneratedAt: fixtureNow,
		Self: &core.StatusSelfSummary{
			Person:  fixtureSelf,
			Goals:   []core.GoalEntry{},
			Urgency: core.StatusUrgencyOnTrack,
		},
		RelationshipGroups: []core.StatusRelationshipGroup{},
		UrgencyGroups:      []core.StatusUrgencyGroup{},
	}
	srv := newTestAPIServer(&stubPersonService{}, &stubStatusService{view: view})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/status")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.StatusView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "Test User", got.Self.Person.Name)
	assert.Equal(t, core.StatusUrgencyOnTrack, got.Self.Urgency)
}

func TestAPI_GetStatus_MethodNotAllowed(t *testing.T) {
	srv := newTestAPIServer(&stubPersonService{}, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPut,
		baseURL+"/api/status", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestAPI_GetStatus_ServiceError_Returns500(t *testing.T) {
	srv := newTestAPIServer(
		&stubPersonService{},
		&stubStatusService{err: assert.AnError},
	)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/status")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

// ---------------------------------------------------------------------------
// Tests: parity — /api/status JSON matches core.StatusView shape
// ---------------------------------------------------------------------------

func TestAPI_GetStatus_ParityWithStatusView(t *testing.T) {
	// Build a known StatusView and ensure the API round-trips it exactly
	// (same field names, same values) — structural parity with whet status --json.
	view := &core.StatusView{
		GeneratedAt: fixtureNow,
		Self: &core.StatusSelfSummary{
			Person:         fixtureSelf,
			Goals:          []core.GoalEntry{},
			OverdueActions: []core.ActionEntry{},
			Urgency:        core.StatusUrgencyOnTrack,
		},
		RelationshipGroups: []core.StatusRelationshipGroup{
			{
				Relationship: "report",
				People: []core.StatusPersonSummary{
					{
						Person:       fixtureReport,
						Relationship: "report",
						Urgency:      core.StatusUrgencyUpcoming,
					},
				},
			},
		},
		UrgencyGroups: []core.StatusUrgencyGroup{},
	}
	// Marshal the original StatusView directly (this is what whet status --json would produce).
	wantBytes, err := json.Marshal(view)
	require.NoError(t, err)

	srv := newTestAPIServer(&stubPersonService{}, &stubStatusService{view: view})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	_, gotBody := fetchRoute(t, baseURL+"/api/status")

	// Unmarshal both into generic maps and compare structurally.
	var want, got map[string]any
	require.NoError(t, json.Unmarshal(wantBytes, &want))
	require.NoError(t, json.Unmarshal([]byte(gotBody), &got))
	assert.Equal(t, want, got)
}

// ---------------------------------------------------------------------------
// Tests: content-type header on all API endpoints
// ---------------------------------------------------------------------------

func TestAPI_AllEndpoints_ContentTypeJSON(t *testing.T) {
	people := &stubPersonService{
		persons:  []*core.PersonRecordView{fixtureReport},
		profiles: map[string]*core.PersonProfileView{"person-001": {Person: fixtureReport}},
	}
	status := &stubStatusService{view: &core.StatusView{
		Self:               &core.StatusSelfSummary{Person: fixtureSelf, Urgency: core.StatusUrgencyOnTrack},
		RelationshipGroups: []core.StatusRelationshipGroup{},
		UrgencyGroups:      []core.StatusUrgencyGroup{},
	}}
	srv := newTestAPIServer(people, status)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	paths := []string{"/api/persons", "/api/persons/person-001", "/api/status"}
	for _, p := range paths {
		t.Run(p, func(t *testing.T) {
			resp, _ := fetchRoute(t, baseURL+p)
			assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
			assert.Contains(t, resp.Header.Get("Content-Type"), "charset=utf-8")
		})
	}
}

// ---------------------------------------------------------------------------
// Helper: assert the uniform error shape
// ---------------------------------------------------------------------------

func assertErrorShape(t *testing.T, body, wantCode string) {
	t.Helper()
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &envelope), "body: %s", body)
	assert.Equal(t, wantCode, envelope.Error.Code)
	assert.NotEmpty(t, envelope.Error.Message)
}
