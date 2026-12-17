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
// Stub GrowthServicer
// ---------------------------------------------------------------------------

type stubGrowthService struct {
	profile *core.GrowthProfileView
	err     error
}

func (s *stubGrowthService) GetPersonGrowthProfile(
	_ context.Context, personID string,
) (*core.GrowthProfileView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.profile, nil
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

var fixtureGrowthProfile = &core.GrowthProfileView{
	PersonID: "person-001",
	Latest: []*core.GrowthAssessmentView{
		{
			ID:          "assess-001",
			PersonID:    "person-001",
			DimensionID: "dim-communication",
			Rating:      4,
			Note:        "Clear communicator.",
			AssessedAt:  time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
		},
	},
	History: []core.GrowthDimensionHistoryView{
		{
			DimensionID: "dim-communication",
			Assessments: []*core.GrowthAssessmentView{
				{
					ID:          "assess-001",
					PersonID:    "person-001",
					DimensionID: "dim-communication",
					Rating:      4,
					AssessedAt:  time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC),
				},
			},
		},
	},
}

var fixtureGrowthProfileEmpty = &core.GrowthProfileView{
	PersonID: "person-001",
	Latest:   []*core.GrowthAssessmentView{},
	History:  []core.GrowthDimensionHistoryView{},
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestGrowthServer(
	people PersonServicer,
	growth GrowthServicer,
) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.growthServicer = growth
	return srv
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons/{id}/growth
// ---------------------------------------------------------------------------

func TestAPI_GetGrowth_ReturnsProfile(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	growth := &stubGrowthService{profile: fixtureGrowthProfile}
	srv := newTestGrowthServer(people, growth)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/growth")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.GrowthProfileView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "person-001", got.PersonID)
	assert.Len(t, got.Latest, 1)
	assert.Equal(t, "dim-communication", got.Latest[0].DimensionID)
	assert.Len(t, got.History, 1)
}

func TestAPI_GetGrowth_EmptyProfile(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	growth := &stubGrowthService{profile: fixtureGrowthProfileEmpty}
	srv := newTestGrowthServer(people, growth)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/growth")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got core.GrowthProfileView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Empty(t, got.Latest)
	assert.Empty(t, got.History)
}

func TestAPI_GetGrowth_NotFound_Returns404(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestGrowthServer(people, &stubGrowthService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/zzz-unknown/growth")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, body, "not_found")
}

func TestAPI_GetGrowth_ServiceError_Returns500(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	growth := &stubGrowthService{err: assert.AnError}
	srv := newTestGrowthServer(people, growth)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/growth")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

func TestAPI_GetGrowth_MethodNotAllowed(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestGrowthServer(people, &stubGrowthService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		baseURL+"/api/persons/person-001/growth", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestAPI_GetGrowth_PrefixResolution(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	growth := &stubGrowthService{profile: fixtureGrowthProfileEmpty}
	srv := newTestGrowthServer(people, growth)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, _ := fetchRoute(t, baseURL+"/api/persons/person-0/growth")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestAPI_GetGrowth_ParityWithGrowthProfileView asserts that the JSON from the
// growth endpoint round-trips to the exact same GrowthProfileView shape
// used by whet growth view <person> --json.
func TestAPI_GetGrowth_ParityWithGrowthProfileView(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	profile := fixtureGrowthProfile
	growth := &stubGrowthService{profile: profile}
	srv := newTestGrowthServer(people, growth)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// Marshal the source view (what whet growth view --json would produce).
	wantBytes, err := json.Marshal(profile)
	require.NoError(t, err)

	_, gotBody := fetchRoute(t, baseURL+"/api/persons/person-001/growth")

	var want, got map[string]any
	require.NoError(t, json.Unmarshal(wantBytes, &want))
	require.NoError(t, json.Unmarshal([]byte(gotBody), &got))
	assert.Equal(t, want, got)
}
