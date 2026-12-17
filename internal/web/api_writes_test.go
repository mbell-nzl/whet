package web

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Compile-time interface assertions.
// GoalService and ActionService satisfy their write interfaces directly
// (the return types are already core view types).
// NoteWriteServicer and GrowthWriteServicer return web-layer views; the
// concrete wiring uses thin adapters (Task 7.5).
// ---------------------------------------------------------------------------

var _ GoalWriteServicer = (*core.GoalService)(nil)
var _ ActionWriteServicer = (*core.ActionService)(nil)

// ---------------------------------------------------------------------------
// Stub write services
// ---------------------------------------------------------------------------

type stubNoteWriteService struct {
	result *core.NoteRecordView
	err    error
}

func (s *stubNoteWriteService) AddNote(
	_ context.Context, personID string, input core.AddNoteInput,
) (*core.NoteRecordView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.result, nil
}

type stubGoalWriteService struct {
	result *core.GoalView
	err    error
}

func (s *stubGoalWriteService) UpdateGoalStatus(
	_ context.Context, goalID, status string, now time.Time,
) (*core.GoalView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.result, nil
}

type stubActionWriteService struct {
	result *core.ActionView
	err    error
}

func (s *stubActionWriteService) UpdateActionStatus(
	_ context.Context, actionID, status string, now time.Time,
) (*core.ActionView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.result, nil
}

type stubGrowthWriteService struct {
	result *core.GrowthAssessmentView
	err    error
}

func (s *stubGrowthWriteService) RecordAssessment(
	_ context.Context, input core.RecordAssessmentInput,
) (*core.GrowthAssessmentView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.result, nil
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

var (
	fixtureCreatedNote = &core.NoteRecordView{
		ID:         "note-new-001",
		PersonID:   "person-001",
		PersonName: "Alex Chen",
		Content:    "Handled the incident well.",
		Category:   "win",
		Visibility: "private",
		Labels:     []string{},
		References: []string{},
		CreatedAt:  fixtureNow,
		UpdatedAt:  fixtureNow,
	}

	fixtureUpdatedGoal = &core.GoalView{
		Goal: &core.GoalRecordView{
			ID:         "goal-001",
			PersonID:   "person-001",
			PersonName: "Alex Chen",
			Title:      "Improve code review quality",
			Status:     "completed",
			CreatedAt:  fixtureNow.Add(-30 * 24 * time.Hour),
			UpdatedAt:  fixtureNow,
		},
		DueState: core.DueStateNone,
	}

	fixtureUpdatedAction = &core.ActionView{
		Action: &core.ActionRecordView{
			ID:          "action-001",
			PersonID:    "person-001",
			PersonName:  "Alex Chen",
			Description: "Prepare design doc",
			OwnerKind:   "manager",
			Status:      "completed",
			CreatedAt:   fixtureNow.Add(-7 * 24 * time.Hour),
			UpdatedAt:   fixtureNow,
		},
		Urgency: core.ActionUrgencyNoDueDate,
	}

	fixtureCreatedAssessment = &core.GrowthAssessmentView{
		ID:          "assess-new-001",
		PersonID:    "person-001",
		DimensionID: "dim-communication",
		Rating:      4,
		Note:        "Strong delivery this quarter.",
		AssessedAt:  fixtureNow,
	}
)

// ---------------------------------------------------------------------------
// Helpers for write server and requests
// ---------------------------------------------------------------------------

// newTestWriteServer builds a Server wired with all stub services.
func newTestWriteServer(
	people PersonServicer,
	noteW NoteWriteServicer,
	goalW GoalWriteServicer,
	actionW ActionWriteServicer,
	growthW GrowthWriteServicer,
) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.noteWriteServicer = noteW
	srv.goalWriteServicer = goalW
	srv.actionWriteServicer = actionW
	srv.growthWriteServicer = growthW
	return srv
}

// postJSON sends a POST with JSON body and returns the response.
func postJSON(t *testing.T, url string, body any) (*http.Response, string) {
	t.Helper()
	return postJSONWithHeaders(t, url, body, nil)
}

// postJSONWithHeaders sends a POST with JSON body and custom headers.
func postJSONWithHeaders(t *testing.T, url string, body any, headers map[string]string) (*http.Response, string) {
	t.Helper()
	return sendJSONRequest(t, http.MethodPost, url, body, headers)
}

// patchJSON sends a PATCH with JSON body and returns the response.
func patchJSON(t *testing.T, url string, body any) (*http.Response, string) {
	t.Helper()
	return sendJSONRequest(t, http.MethodPatch, url, body, nil)
}

func patchJSONWithHeaders(t *testing.T, url string, body any, headers map[string]string) (*http.Response, string) {
	t.Helper()
	return sendJSONRequest(t, http.MethodPatch, url, body, headers)
}

func sendJSONRequest(
	t *testing.T, method, url string, body any, headers map[string]string,
) (*http.Response, string) {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}

	req, err := http.NewRequestWithContext(context.Background(), method, url, &buf)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })

	var rb bytes.Buffer
	_, err = rb.ReadFrom(resp.Body)
	require.NoError(t, err)
	return resp, rb.String()
}

// ---------------------------------------------------------------------------
// Tests: POST /api/persons/{id}/notes (note add)
// ---------------------------------------------------------------------------

func TestAPI_PostNote_HappyPath_Returns201(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	noteW := &stubNoteWriteService{result: fixtureCreatedNote}
	srv := newTestWriteServer(people, noteW, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{
		"content":  "Handled the incident well.",
		"category": "win",
	}
	resp, respBody := postJSON(t, baseURL+"/api/persons/person-001/notes", body)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
	assert.NotEmpty(t, resp.Header.Get("Location"))

	var got core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(respBody), &got))
	assert.Equal(t, "note-new-001", got.ID)
	assert.Equal(t, "win", got.Category)
}

func TestAPI_PostNote_MissingContent_Returns400(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	noteW := &stubNoteWriteService{}
	srv := newTestWriteServer(people, noteW, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"category": "win"}
	resp, respBody := postJSON(t, baseURL+"/api/persons/person-001/notes", body)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PostNote_ValidationError_Returns400(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	noteW := &stubNoteWriteService{err: fmt.Errorf("invalid category")}
	srv := newTestWriteServer(people, noteW, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"content": "Some note", "category": "invalid"}
	resp, respBody := postJSON(t, baseURL+"/api/persons/person-001/notes", body)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PostNote_UnknownPerson_Returns404(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	noteW := &stubNoteWriteService{}
	srv := newTestWriteServer(people, noteW, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"content": "Some note"}
	resp, respBody := postJSON(t, baseURL+"/api/persons/zzz-unknown/notes", body)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, respBody, "not_found")
}

func TestAPI_PostNote_EmptyBody_Returns400(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, &stubNoteWriteService{}, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		baseURL+"/api/persons/person-001/notes", strings.NewReader(""))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func TestAPI_PostNote_WrongContentType_Returns415(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, &stubNoteWriteService{}, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		baseURL+"/api/persons/person-001/notes",
		strings.NewReader(`content=some+note`))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusUnsupportedMediaType, resp.StatusCode)
}

func TestAPI_PostNote_CSRFGuard_RejectsExternalOrigin(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, &stubNoteWriteService{result: fixtureCreatedNote}, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"content": "Some note"}
	resp, respBody := postJSONWithHeaders(t, baseURL+"/api/persons/person-001/notes", body,
		map[string]string{"Origin": "https://evil.example.com"})
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assertErrorShape(t, respBody, "forbidden")
}

func TestAPI_PostNote_CSRFGuard_AllowsLocalhostOrigin(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, &stubNoteWriteService{result: fixtureCreatedNote}, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	_, port, err := net.SplitHostPort(srv.Addr())
	require.NoError(t, err)

	body := map[string]any{"content": "Some note"}
	resp, _ := postJSONWithHeaders(t, baseURL+"/api/persons/person-001/notes", body,
		map[string]string{"Origin": "http://localhost:" + port})
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestAPI_PostNote_CSRFGuard_Allows127Origin(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, &stubNoteWriteService{result: fixtureCreatedNote}, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	_, port, err := net.SplitHostPort(srv.Addr())
	require.NoError(t, err)

	body := map[string]any{"content": "Some note"}
	resp, _ := postJSONWithHeaders(t, baseURL+"/api/persons/person-001/notes", body,
		map[string]string{"Origin": "http://127.0.0.1:" + port})
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestAPI_PostNote_CSRFGuard_AllowsNoOriginHeader(t *testing.T) {
	// Requests without Origin header (e.g. curl) are allowed because the
	// listener is localhost-only and v1 has no auth.
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, &stubNoteWriteService{result: fixtureCreatedNote}, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"content": "Some note"}
	resp, _ := postJSON(t, baseURL+"/api/persons/person-001/notes", body)
	// http.Get does not send Origin header.
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
}

func TestAPI_PostNote_WithLabelsAndReferences(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	created := &core.NoteRecordView{
		ID:         "note-x",
		PersonID:   "person-001",
		Content:    "Rich note",
		Category:   "observation",
		Visibility: "shareable",
		Labels:     []string{"kudos", "q2"},
		References: []string{"https://example.com/pr/1"},
		CreatedAt:  fixtureNow,
		UpdatedAt:  fixtureNow,
	}
	noteW := &stubNoteWriteService{result: created}
	srv := newTestWriteServer(people, noteW, nil, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{
		"content":    "Rich note",
		"category":   "observation",
		"visibility": "shareable",
		"labels":     []string{"kudos", "q2"},
		"references": []string{"https://example.com/pr/1"},
	}
	resp, respBody := postJSON(t, baseURL+"/api/persons/person-001/notes", body)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var got core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(respBody), &got))
	assert.Equal(t, []string{"kudos", "q2"}, got.Labels)
	assert.Equal(t, []string{"https://example.com/pr/1"}, got.References)
}

// Round-trip parity: POST note then read GET notes reflects the new note.
func TestAPI_PostNote_RoundTripParity(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	// Start with no notes. Use a shared store via pointer so both read and write
	// see the same slice after mutation.
	sharedStore := &[]*core.NoteRecordView{}
	noteR := &ptrNoteService{store: sharedStore}
	noteW := &roundTripNoteService{store: sharedStore, created: fixtureCreatedNote}
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.noteServicer = noteR
	srv.noteWriteServicer = noteW
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	// Before write: no notes
	respBefore, bodyBefore := fetchRoute(t, baseURL+"/api/persons/person-001/notes")
	assert.Equal(t, http.StatusOK, respBefore.StatusCode)
	var before []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(bodyBefore), &before))
	assert.Len(t, before, 0)

	// Write
	body := map[string]any{"content": "Handled the incident well.", "category": "win"}
	resp, _ := postJSON(t, baseURL+"/api/persons/person-001/notes", body)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// After write: note appears in subsequent GET
	respAfter, bodyAfter := fetchRoute(t, baseURL+"/api/persons/person-001/notes")
	assert.Equal(t, http.StatusOK, respAfter.StatusCode)
	var after []*core.NoteRecordView
	require.NoError(t, json.Unmarshal([]byte(bodyAfter), &after))
	assert.Len(t, after, 1)
	assert.Equal(t, "note-new-001", after[0].ID)
}

// ptrNoteService reads from a shared pointer-to-slice so mutations by
// roundTripNoteService are immediately visible on the next GET.
type ptrNoteService struct {
	store *[]*core.NoteRecordView
}

func (s *ptrNoteService) ListPersonNotes(
	_ context.Context, _ string, _ core.NoteFilterParams,
) ([]*core.NoteRecordView, error) {
	return *s.store, nil
}

// roundTripNoteService simulates a write that updates the shared store.
type roundTripNoteService struct {
	store   *[]*core.NoteRecordView
	created *core.NoteRecordView
}

func (s *roundTripNoteService) AddNote(
	_ context.Context, _ string, _ core.AddNoteInput,
) (*core.NoteRecordView, error) {
	*s.store = append(*s.store, s.created)
	return s.created, nil
}

// ---------------------------------------------------------------------------
// Tests: PATCH /api/goals/{id}
// ---------------------------------------------------------------------------

func TestAPI_PatchGoal_HappyPath_Returns200(t *testing.T) {
	goalW := &stubGoalWriteService{result: fixtureUpdatedGoal}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/goals/goal-001", map[string]any{"status": "completed"})
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.GoalView
	require.NoError(t, json.Unmarshal([]byte(respBody), &got))
	require.NotNil(t, got.Goal)
	assert.Equal(t, "completed", got.Goal.Status)
}

func TestAPI_PatchGoal_MissingStatus_Returns400(t *testing.T) {
	goalW := &stubGoalWriteService{}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/goals/goal-001", map[string]any{})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PatchGoal_ValidationError_Returns400(t *testing.T) {
	goalW := &stubGoalWriteService{err: fmt.Errorf("invalid status")}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/goals/goal-001", map[string]any{"status": "invalid"})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PatchGoal_NotFound_Returns404(t *testing.T) {
	goalW := &stubGoalWriteService{err: fmt.Errorf("goal %q was not found", "zzz")}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/goals/zzz", map[string]any{"status": "completed"})
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, respBody, "not_found")
}

func TestAPI_PatchGoal_WrongMethod_Returns405(t *testing.T) {
	srv := newTestWriteServer(&stubPersonService{}, nil, &stubGoalWriteService{}, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPut,
		baseURL+"/api/goals/goal-001", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("Allow"))
}

func TestAPI_PatchGoal_WrongContentType_Returns415(t *testing.T) {
	goalW := &stubGoalWriteService{}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		baseURL+"/api/goals/goal-001",
		strings.NewReader("status=completed"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "text/plain")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusUnsupportedMediaType, resp.StatusCode)
}

func TestAPI_PatchGoal_CSRFGuard_RejectsExternalOrigin(t *testing.T) {
	goalW := &stubGoalWriteService{result: fixtureUpdatedGoal}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSONWithHeaders(t, baseURL+"/api/goals/goal-001",
		map[string]any{"status": "completed"},
		map[string]string{"Origin": "https://evil.example.com"})
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assertErrorShape(t, respBody, "forbidden")
}

// Round-trip parity: PATCH goal then GET persons/{id} reflects new status.
// (Stub-level: we confirm the updated entity is returned directly.)
func TestAPI_PatchGoal_RoundTrip_UpdatedEntityInResponse(t *testing.T) {
	goalW := &stubGoalWriteService{result: fixtureUpdatedGoal}
	srv := newTestWriteServer(&stubPersonService{}, nil, goalW, nil, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/goals/goal-001", map[string]any{"status": "completed"})
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var got core.GoalView
	require.NoError(t, json.Unmarshal([]byte(respBody), &got))
	assert.Equal(t, "completed", got.Goal.Status)
}

// ---------------------------------------------------------------------------
// Tests: PATCH /api/actions/{id}
// ---------------------------------------------------------------------------

func TestAPI_PatchAction_HappyPath_Returns200(t *testing.T) {
	actionW := &stubActionWriteService{result: fixtureUpdatedAction}
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, actionW, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/actions/action-001", map[string]any{"status": "completed"})
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.ActionView
	require.NoError(t, json.Unmarshal([]byte(respBody), &got))
	require.NotNil(t, got.Action)
	assert.Equal(t, "completed", got.Action.Status)
}

func TestAPI_PatchAction_MissingStatus_Returns400(t *testing.T) {
	actionW := &stubActionWriteService{}
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, actionW, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/actions/action-001", map[string]any{})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PatchAction_ValidationError_Returns400(t *testing.T) {
	actionW := &stubActionWriteService{err: fmt.Errorf("status must be one of open, completed")}
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, actionW, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/actions/action-001", map[string]any{"status": "invalid"})
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PatchAction_NotFound_Returns404(t *testing.T) {
	actionW := &stubActionWriteService{err: fmt.Errorf("action %q was not found", "zzz")}
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, actionW, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSON(t, baseURL+"/api/actions/zzz", map[string]any{"status": "completed"})
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, respBody, "not_found")
}

func TestAPI_PatchAction_WrongMethod_Returns405(t *testing.T) {
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, &stubActionWriteService{}, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete,
		baseURL+"/api/actions/action-001", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("Allow"))
}

func TestAPI_PatchAction_WrongContentType_Returns415(t *testing.T) {
	actionW := &stubActionWriteService{}
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, actionW, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPatch,
		baseURL+"/api/actions/action-001",
		strings.NewReader("status=completed"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "text/plain")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusUnsupportedMediaType, resp.StatusCode)
}

func TestAPI_PatchAction_CSRFGuard_RejectsExternalOrigin(t *testing.T) {
	actionW := &stubActionWriteService{result: fixtureUpdatedAction}
	srv := newTestWriteServer(&stubPersonService{}, nil, nil, actionW, nil)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	resp, respBody := patchJSONWithHeaders(t, baseURL+"/api/actions/action-001",
		map[string]any{"status": "completed"},
		map[string]string{"Origin": "https://evil.example.com"})
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assertErrorShape(t, respBody, "forbidden")
}

// ---------------------------------------------------------------------------
// Tests: POST /api/persons/{id}/growth/{dimension_id}/assessments
// ---------------------------------------------------------------------------

func TestAPI_PostAssessment_HappyPath_Returns201(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	growthW := &stubGrowthWriteService{result: fixtureCreatedAssessment}
	srv := newTestWriteServer(people, nil, nil, nil, growthW)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{
		"rating": 4,
		"note":   "Strong delivery this quarter.",
	}
	resp, respBody := postJSON(t,
		baseURL+"/api/persons/person-001/growth/dim-communication/assessments", body)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.GrowthAssessmentView
	require.NoError(t, json.Unmarshal([]byte(respBody), &got))
	assert.Equal(t, "assess-new-001", got.ID)
	assert.Equal(t, 4, got.Rating)
}

func TestAPI_PostAssessment_MissingRating_Returns400(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	growthW := &stubGrowthWriteService{}
	srv := newTestWriteServer(people, nil, nil, nil, growthW)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"note": "Good work"}
	resp, respBody := postJSON(t,
		baseURL+"/api/persons/person-001/growth/dim-communication/assessments", body)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PostAssessment_ValidationError_Returns400(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	growthW := &stubGrowthWriteService{err: fmt.Errorf("rating 99 is out of range")}
	srv := newTestWriteServer(people, nil, nil, nil, growthW)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"rating": 99, "note": "Over range"}
	resp, respBody := postJSON(t,
		baseURL+"/api/persons/person-001/growth/dim-communication/assessments", body)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	assertErrorShape(t, respBody, "bad_request")
}

func TestAPI_PostAssessment_UnknownPerson_Returns404(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	growthW := &stubGrowthWriteService{}
	srv := newTestWriteServer(people, nil, nil, nil, growthW)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"rating": 3}
	resp, respBody := postJSON(t,
		baseURL+"/api/persons/zzz-unknown/growth/dim-communication/assessments", body)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, respBody, "not_found")
}

func TestAPI_PostAssessment_UnknownDimension_Returns404(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	growthW := &stubGrowthWriteService{err: fmt.Errorf("dimension %q not found", "zzz")}
	srv := newTestWriteServer(people, nil, nil, nil, growthW)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"rating": 3}
	resp, respBody := postJSON(t,
		baseURL+"/api/persons/person-001/growth/zzz/assessments", body)
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, respBody, "not_found")
}

func TestAPI_PostAssessment_WrongMethod_Returns405(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, nil, nil, nil, &stubGrowthWriteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		baseURL+"/api/persons/person-001/growth/dim-communication/assessments", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	assert.NotEmpty(t, resp.Header.Get("Allow"))
}

func TestAPI_PostAssessment_WrongContentType_Returns415(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestWriteServer(people, nil, nil, nil, &stubGrowthWriteService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		baseURL+"/api/persons/person-001/growth/dim-communication/assessments",
		strings.NewReader("rating=3"))
	require.NoError(t, err)
	req.Header.Set("Content-Type", "text/plain")
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusUnsupportedMediaType, resp.StatusCode)
}

func TestAPI_PostAssessment_CSRFGuard_RejectsExternalOrigin(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	growthW := &stubGrowthWriteService{result: fixtureCreatedAssessment}
	srv := newTestWriteServer(people, nil, nil, nil, growthW)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() { cancel(); require.NoError(t, <-done) })

	body := map[string]any{"rating": 4}
	resp, respBody := postJSONWithHeaders(t,
		baseURL+"/api/persons/person-001/growth/dim-communication/assessments",
		body,
		map[string]string{"Origin": "https://evil.example.com"})
	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assertErrorShape(t, respBody, "forbidden")
}

// ---------------------------------------------------------------------------
// Tests: CSRF guard helper
// ---------------------------------------------------------------------------

func TestCSRFGuard_AllowsEmptyOrigin(t *testing.T) {
	// No Origin header at all — must pass (curl, CLI, programmatic).
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:4269/api/test", nil)
	assert.True(t, isOriginAllowed(req, "127.0.0.1:4269"))
}

func TestCSRFGuard_AllowsLocalhostOrigin(t *testing.T) {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:4269/api/test", nil)
	req.Header.Set("Origin", "http://localhost:4269")
	assert.True(t, isOriginAllowed(req, "127.0.0.1:4269"))
}

func TestCSRFGuard_Allows127Origin(t *testing.T) {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:4269/api/test", nil)
	req.Header.Set("Origin", "http://127.0.0.1:4269")
	assert.True(t, isOriginAllowed(req, "127.0.0.1:4269"))
}

func TestCSRFGuard_RejectsExternalOrigin(t *testing.T) {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:4269/api/test", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	assert.False(t, isOriginAllowed(req, "127.0.0.1:4269"))
}

func TestCSRFGuard_RejectsOriginWrongPort(t *testing.T) {
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, "http://127.0.0.1:4269/api/test", nil)
	req.Header.Set("Origin", "http://localhost:9999")
	assert.False(t, isOriginAllowed(req, "127.0.0.1:4269"))
}
