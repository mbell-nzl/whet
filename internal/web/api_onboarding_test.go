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
// Stub OnboardingServicer
// ---------------------------------------------------------------------------

type stubOnboardingService struct {
	progress *core.OnboardingProgressView
	err      error
}

func (s *stubOnboardingService) GetPersonOnboardingProgress(
	_ context.Context, personID string,
) (*core.OnboardingProgressView, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.progress, nil
}

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

var fixtureOnboardingProgress = &core.OnboardingProgressView{
	TemplateName:        "Engineering New Hire",
	CompletedMilestones: 2,
	PendingMilestones:   3,
	Overdue: []*core.OnboardingMilestoneView{
		{
			ID:            "ms-001",
			PlanID:        "plan-001",
			Title:         "Complete security training",
			Category:      "compliance",
			ExpectedDate:  "2026-04-01",
			Status:        "pending",
			SortOrder:     1,
			CompletedAt:   nil,
			LinkedNoteIDs: []string{},
		},
	},
	Current:  []*core.OnboardingMilestoneView{},
	Upcoming: []*core.OnboardingMilestoneView{},
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newTestOnboardingServer(
	people PersonServicer,
	onboarding OnboardingServicer,
) *Server {
	srv := NewServer(0, WithAutoOpen(false))
	srv.personServicer = people
	srv.statusServicer = &stubStatusService{view: &core.StatusView{}}
	srv.onboardingServicer = onboarding
	return srv
}

// ---------------------------------------------------------------------------
// Tests: GET /api/persons/{id}/onboarding
// ---------------------------------------------------------------------------

func TestAPI_GetOnboarding_ReturnsProgress(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	onboarding := &stubOnboardingService{progress: fixtureOnboardingProgress}
	srv := newTestOnboardingServer(people, onboarding)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/onboarding")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")

	var got core.OnboardingProgressView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "Engineering New Hire", got.TemplateName)
	assert.Equal(t, 2, got.CompletedMilestones)
	assert.Equal(t, 3, got.PendingMilestones)
	assert.Len(t, got.Overdue, 1)
}

// TestAPI_GetOnboarding_NoPlan_ReturnsNull verifies that the endpoint returns
// the JSON literal null when the person has no active onboarding plan.
// This is the documented empty-state: null body, 200 status.
func TestAPI_GetOnboarding_NoPlan_ReturnsNull(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	// nil progress = no active plan
	onboarding := &stubOnboardingService{progress: nil}
	srv := newTestOnboardingServer(people, onboarding)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/onboarding")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
	// The body should be the JSON null literal.
	assert.Equal(t, "null\n", body)
}

func TestAPI_GetOnboarding_NotFound_Returns404(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestOnboardingServer(people, &stubOnboardingService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/zzz-unknown/onboarding")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assertErrorShape(t, body, "not_found")
}

func TestAPI_GetOnboarding_ServiceError_Returns500(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	onboarding := &stubOnboardingService{err: assert.AnError}
	srv := newTestOnboardingServer(people, onboarding)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/onboarding")
	assert.Equal(t, http.StatusInternalServerError, resp.StatusCode)
	assertErrorShape(t, body, "internal_error")
}

func TestAPI_GetOnboarding_MethodNotAllowed(t *testing.T) {
	people := &stubPersonService{persons: []*core.PersonRecordView{fixtureReport}}
	srv := newTestOnboardingServer(people, &stubOnboardingService{})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPut,
		baseURL+"/api/persons/person-001/onboarding", nil)
	require.NoError(t, err)
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
}

func TestAPI_GetOnboarding_PrefixResolution(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	onboarding := &stubOnboardingService{progress: nil}
	srv := newTestOnboardingServer(people, onboarding)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	// Prefix resolution should work
	resp, _ := fetchRoute(t, baseURL+"/api/persons/person-0/onboarding")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

// TestAPI_GetOnboarding_OverdueHasMilestone checks that the overdue array is
// non-empty when the stub returns overdue milestones.
func TestAPI_GetOnboarding_OverdueHasMilestone(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	progress := &core.OnboardingProgressView{
		TemplateName:        "Plan A",
		CompletedMilestones: 0,
		PendingMilestones:   1,
		Overdue: []*core.OnboardingMilestoneView{
			{
				ID:            "ms-overdue",
				PlanID:        "plan-X",
				Title:         "Overdue task",
				Category:      "setup",
				ExpectedDate:  "2026-03-01",
				Status:        "pending",
				SortOrder:     1,
				CompletedAt:   nil,
				LinkedNoteIDs: []string{},
			},
		},
		Current:  []*core.OnboardingMilestoneView{},
		Upcoming: []*core.OnboardingMilestoneView{},
	}
	onboarding := &stubOnboardingService{progress: progress}
	srv := newTestOnboardingServer(people, onboarding)
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/onboarding")
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	var got core.OnboardingProgressView
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	require.Len(t, got.Overdue, 1)
	// Verify the time.Time zero value for CompletedAt produces null in JSON
	assert.Nil(t, got.Overdue[0].CompletedAt)
}

// Suppress unused import warning — time is used in fixtureOnboardingProgress above.
var _ = time.Now
