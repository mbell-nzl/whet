package web

import (
	"net/http"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
)

// validNoteCategories is the API-boundary set of accepted note categories.
// Must stay in sync with core.validNoteCategories.
var validNoteCategories = map[string]bool{
	"observation": true,
	"win":         true,
	"concern":     true,
	"feedback":    true,
	"follow_up":   true,
}

// handleGetNotes returns a handler for GET /api/persons/{id}/notes.
// personID is already resolved by the subrouter.
func handleGetNotes(notes NoteServicer, personID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		params, ok := parseNoteFilterParams(w, r)
		if !ok {
			return
		}

		noteList, err := notes.ListPersonNotes(r.Context(), personID, params)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to list notes")
			return
		}
		writeJSON(w, http.StatusOK, noteList)
	})
}

// parseNoteFilterParams parses and validates the notes query parameters.
// Returns (params, true) on success, writes a 400 error and returns (_, false) on failure.
func parseNoteFilterParams(w http.ResponseWriter, r *http.Request) (core.NoteFilterParams, bool) {
	q := r.URL.Query()
	var params core.NoteFilterParams

	if sinceStr := q.Get("since"); sinceStr != "" {
		t, err := time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest,
				"since must be an RFC3339 timestamp")
			return core.NoteFilterParams{}, false
		}
		params.Since = &t
	}

	if untilStr := q.Get("until"); untilStr != "" {
		t, err := time.Parse(time.RFC3339, untilStr)
		if err != nil {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest,
				"until must be an RFC3339 timestamp")
			return core.NoteFilterParams{}, false
		}
		params.Until = &t
	}

	if cat := strings.TrimSpace(q.Get("category")); cat != "" {
		normalized := strings.ReplaceAll(strings.ToLower(cat), "-", "_")
		if !validNoteCategories[normalized] {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest,
				"invalid category: must be one of observation, win, concern, feedback, follow_up")
			return core.NoteFilterParams{}, false
		}
		params.Category = normalized
	}

	if vis := strings.ToLower(strings.TrimSpace(q.Get("visibility"))); vis != "" {
		if vis != "private" && vis != "shareable" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest,
				"invalid visibility: must be private or shareable")
			return core.NoteFilterParams{}, false
		}
		params.Visibility = vis
	}

	return params, true
}
