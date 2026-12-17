package web

import (
	"net/http"
	"testing"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Tests: handlePersonSubrouter — unknown sub-path returns JSON 404
// ---------------------------------------------------------------------------

func TestAPI_PersonSubrouter_UnknownSubPath_Returns404JSON(t *testing.T) {
	people := &stubPersonService{
		persons: []*core.PersonRecordView{fixtureReport},
	}
	srv := newTestAPIServer(people, &stubStatusService{view: &core.StatusView{}})
	baseURL, cancel, done := startTestServer(t, srv)
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})

	resp, body := fetchRoute(t, baseURL+"/api/persons/person-001/unknown")
	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Content-Type"), "application/json")
	assertErrorShape(t, body, "not_found")
}
