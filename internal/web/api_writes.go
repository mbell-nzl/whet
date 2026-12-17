package web

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
)

// Write endpoint error code for CSRF/origin rejection.
const apiErrForbidden = "forbidden"

// requireJSONContentType checks that the request uses Content-Type: application/json.
// Returns false and writes a 415 response if the check fails.
func requireJSONContentType(w http.ResponseWriter, r *http.Request) bool {
	ct := r.Header.Get("Content-Type")
	if !strings.Contains(strings.ToLower(ct), "application/json") {
		writeAPIError(w, http.StatusUnsupportedMediaType, apiErrBadRequest,
			"Content-Type must be application/json")
		return false
	}
	return true
}

// isOriginAllowed reports whether the request's Origin header is acceptable.
//
// Rule: if Origin is absent, the request is allowed (curl, CLI tools, programmatic
// clients on the localhost-only listener). If Origin is present, it must be either
// http://localhost:<port> or http://127.0.0.1:<port> where <port> matches the
// server's bound listener address.
func isOriginAllowed(r *http.Request, listenerAddr string) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	_, port, err := net.SplitHostPort(listenerAddr)
	if err != nil {
		return false
	}
	allowed := []string{
		"http://localhost:" + port,
		"http://127.0.0.1:" + port,
	}
	for _, a := range allowed {
		if origin == a {
			return true
		}
	}
	return false
}

// csrfGuard wraps a handler with the same-origin check documented in isOriginAllowed.
// listenerAddr is called at request time to get the current bound address (host:port).
func csrfGuard(listenerAddr func() string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isOriginAllowed(r, listenerAddr()) {
			writeAPIError(w, http.StatusForbidden, apiErrForbidden,
				"cross-origin requests are not allowed")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// decodeJSONBody decodes the request body into dst.
// Returns false and writes a 400 error if decoding fails or the body is empty.
func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.ContentLength == 0 {
		writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "request body is required")
		return false
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeAPIError(w, http.StatusBadRequest, apiErrBadRequest,
			fmt.Sprintf("invalid JSON body: %s", err.Error()))
		return false
	}
	return true
}

// isNotFoundError reports whether an error message looks like a "not found" error
// returned by a core service.
func isNotFoundError(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "was not found")
}

// ---------------------------------------------------------------------------
// POST /api/persons/{id}/notes
// ---------------------------------------------------------------------------

// noteAddRequest is the parsed body for POST /api/persons/{id}/notes.
type noteAddRequest struct {
	Content    string   `json:"content"`
	Category   string   `json:"category"`
	Visibility string   `json:"visibility"`
	Labels     []string `json:"labels"`
	References []string `json:"references"`
}

// handlePostNote returns a handler for POST /api/persons/{id}/notes.
// personID must already be resolved by the caller.
// listenerAddr returns the current bound address for the CSRF guard.
func handlePostNote(listenerAddr func() string, notes NoteWriteServicer, personID string) http.Handler {
	return csrfGuard(listenerAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !requireJSONContentType(w, r) {
			return
		}

		var req noteAddRequest
		if !decodeJSONBody(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.Content) == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "content is required")
			return
		}

		input := core.AddNoteInput{
			PersonRef:  personID,
			Content:    req.Content,
			Category:   req.Category,
			Visibility: req.Visibility,
			Labels:     req.Labels,
			References: req.References,
		}

		note, err := notes.AddNote(r.Context(), personID, input)
		if err != nil {
			if isNotFoundError(err) {
				writeAPIError(w, http.StatusNotFound, apiErrNotFound, err.Error())
				return
			}
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, err.Error())
			return
		}

		// Location header: points at the note resource (pattern for future GET /api/notes/{id}).
		w.Header().Set("Location", "/api/notes/"+note.ID)
		writeJSON(w, http.StatusCreated, note)
	}))
}

// ---------------------------------------------------------------------------
// PATCH /api/goals/{id}
// ---------------------------------------------------------------------------

// goalStatusRequest is the parsed body for PATCH /api/goals/{id}.
type goalStatusRequest struct {
	Status string `json:"status"`
}

// handlePatchGoalStatus returns a handler for PATCH /api/goals/{id}.
func handlePatchGoalStatus(goals GoalWriteServicer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !requireJSONContentType(w, r) {
			return
		}

		goalID := strings.TrimPrefix(r.URL.Path, "/api/goals/")
		goalID = strings.TrimSpace(goalID)
		if goalID == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "goal id is required")
			return
		}

		var req goalStatusRequest
		if !decodeJSONBody(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.Status) == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "status is required")
			return
		}

		view, err := goals.UpdateGoalStatus(r.Context(), goalID, req.Status, time.Time{})
		if err != nil {
			if isNotFoundError(err) {
				writeAPIError(w, http.StatusNotFound, apiErrNotFound, err.Error())
				return
			}
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, view)
	})
}

// ---------------------------------------------------------------------------
// PATCH /api/actions/{id}
// ---------------------------------------------------------------------------

// actionStatusRequest is the parsed body for PATCH /api/actions/{id}.
type actionStatusRequest struct {
	Status string `json:"status"`
}

// handlePatchActionStatus returns a handler for PATCH /api/actions/{id}.
func handlePatchActionStatus(actions ActionWriteServicer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !requireJSONContentType(w, r) {
			return
		}

		actionID := strings.TrimPrefix(r.URL.Path, "/api/actions/")
		actionID = strings.TrimSpace(actionID)
		if actionID == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "action id is required")
			return
		}

		var req actionStatusRequest
		if !decodeJSONBody(w, r, &req) {
			return
		}
		if strings.TrimSpace(req.Status) == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "status is required")
			return
		}

		view, err := actions.UpdateActionStatus(r.Context(), actionID, req.Status, time.Time{})
		if err != nil {
			if isNotFoundError(err) {
				writeAPIError(w, http.StatusNotFound, apiErrNotFound, err.Error())
				return
			}
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusOK, view)
	})
}

// ---------------------------------------------------------------------------
// POST /api/persons/{id}/growth/{dimension_id}/assessments
// ---------------------------------------------------------------------------

// assessmentRequest is the parsed body for the growth assessment endpoint.
type assessmentRequest struct {
	Rating *int   `json:"rating"`
	Note   string `json:"note"`
}

// handlePostAssessment returns a handler for POST /api/persons/{id}/growth/{dim_id}/assessments.
// personID must already be resolved by the caller. dimensionID is the raw segment.
// listenerAddr returns the current bound address for the CSRF guard.
func handlePostAssessment(
	listenerAddr func() string, growth GrowthWriteServicer, personID, dimensionID string,
) http.Handler {
	return csrfGuard(listenerAddr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !requireJSONContentType(w, r) {
			return
		}

		var req assessmentRequest
		if !decodeJSONBody(w, r, &req) {
			return
		}
		if req.Rating == nil {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "rating is required")
			return
		}

		input := core.RecordAssessmentInput{
			PersonID:    personID,
			DimensionID: dimensionID,
			Rating:      *req.Rating,
			Note:        req.Note,
		}

		assessment, err := growth.RecordAssessment(r.Context(), input)
		if err != nil {
			if isNotFoundError(err) {
				writeAPIError(w, http.StatusNotFound, apiErrNotFound, err.Error())
				return
			}
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, err.Error())
			return
		}

		writeJSON(w, http.StatusCreated, assessment)
	}))
}
