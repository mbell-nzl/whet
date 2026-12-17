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
// Stub MeetingServicer
// ---------------------------------------------------------------------------

type stubMeetingService struct {
	meetings []*core.MeetingHistoryEntry
	err      error
}

func (s *stubMeetingService) ListPersonMeetings(
	_ context.Context, personID string,
) ([]*core.MeetingHistoryEntry, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.meetings, nil
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

var (
	fixtureMeeting1 = &core.MeetingHistoryEntry{
		ID:               "meeting-001",
		PersonID:         "person-001",
		PersonName:       "Alex Chen",
		TemplateName:     "1:1",
		MeetingDate:      "2026-04-01",
		HasSummary:       false,
		TemplateSnapshot: []core.MeetingTemplateSnapshotSectionView{},
		CreatedAt:        time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
		UpdatedAt:        time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
	}

	fixtureMeeting2 = &core.MeetingHistoryEntry{
		ID:               "meeting-002",
		PersonID:         "person-001",
		PersonName:       "Alex Chen",
		TemplateName:     "1:1",
		MeetingDate:      "2026-04-15",
		HasSummary:       true,
		Summary:          "Discussed roadmap.",
		TemplateSnapshot: []core.MeetingTemplateSnapshotSectionView{},
		CreatedAt:        time.Date(2026, 4, 15, 9, 0, 0, 0, time.UTC),
		UpdatedAt:        time.Date(2026, 4, 15, 9, 0, 0, 0, time.UTC),
	}
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestMeetingsServer(
	people PersonServicer,
	meetings MeetingServicer,
) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.meetingServicer = meetings
	return srv
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons/{id}/meetings
// ---------------------------------------------------------------------------

func TestAPI_GetMeetings_ReturnsList(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	meetings := &stubMeetingService{
		meetings: []*core.MeetingHistoryEntry{fixtureMeeting2, fixtureMeeting1},
	}
	srv := newTestMeetingsServer(people, meetings)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/meetings")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got []*core.MeetingHistoryEntry
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Len(t, got, 2)
	// newest-first: meeting-002 first
	assert.Equal(t, "meeting-002", got[0].ID)
	assert.Equal(t, "meeting-001", got[1].ID)
}

func TestAPI_GetMeetings_EmptyList(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	meetings := &stubMeetingService{meetings: []*core.MeetingHistoryEntry{}}
	srv := newTestMeetingsServer(people, meetings)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/meetings")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.MeetingHistoryEntry
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Empty(t, got)
}

func TestAPI_GetMeetings_NotFound_Returns404(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestMeetingsServer(people, &stubMeetingService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/zzz-unknown/meetings")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, body, "not_found")
}

func TestAPI_GetMeetings_ServiceError_Returns500(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	meetings := &stubMeetingService{err: assert.AnError}
	srv := newTestMeetingsServer(people, meetings)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/meetings")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

func TestAPI_GetMeetings_MethodNotAllowed(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestMeetingsServer(people, &stubMeetingService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete,
		baseURL+"/api/persons/person-001/meetings", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestAPI_GetMeetings_PrefixResolution(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	meetings := &stubMeetingService{
		meetings: []*core.MeetingHistoryEntry{fixtureMeeting1},
	}
	srv := newTestMeetingsServer(people, meetings)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-0/meetings")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got []*core.MeetingHistoryEntry
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Len(t, got, 1)
}
