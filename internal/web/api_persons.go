package web

import (
	"errors"
	"net/http"
	"strings"

	"github.com/mbell-nzl/whet/internal/core"
)

// handlePersonSubrouter dispatches /api/persons/{id} and /api/persons/{id}/{sub}
// to the appropriate handler based on the path suffix and HTTP method.
func handlePersonSubrouter(svc apiServices) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rest := strings.TrimPrefix(r.URL.Path, "/api/persons/")
		idSeg, sub, hasSub := strings.Cut(rest, "/")
		idSeg = strings.TrimSpace(idSeg)
		if idSeg == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "person id is required")
			return
		}

		if !hasSub {
			if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet+", OPTIONS")
				writeAPIError(w, http.StatusMethodNotAllowed,
					apiErrBadRequest, "method "+r.Method+" not allowed")
				return
			}
			handleGetPersonByID(svc.people).ServeHTTP(w, r)
			return
		}

		personID, err := svc.people.ResolvePersonID(r.Context(), idSeg)
		if err != nil {
			writeResolveError(w, err, idSeg)
			return
		}

		dispatchPersonSub(w, r, svc, personID, sub)
	})
}

// dispatchPersonSub routes /api/persons/{id}/{sub} to the correct sub-handler.
func dispatchPersonSub(
	w http.ResponseWriter, r *http.Request, svc apiServices, personID, sub string,
) {
	switch {
	case sub == "notes":
		dispatchNotes(w, r, svc, personID)
	case sub == "meetings":
		dispatchGetOnly(w, r, svc.meetings, func(h MeetingServicer) http.Handler {
			return handleGetMeetings(h, personID)
		})
	case sub == "growth":
		dispatchGetOnly(w, r, svc.growth, func(h GrowthServicer) http.Handler {
			return handleGetGrowth(h, personID)
		})
	case strings.HasPrefix(sub, "growth/") && strings.HasSuffix(sub, "/assessments"):
		dispatchGrowthAssessments(w, r, svc, personID, sub)
	case sub == "onboarding":
		dispatchGetOnly(w, r, svc.onboarding, func(h OnboardingServicer) http.Handler {
			return handleGetOnboarding(h, personID)
		})
	case sub == "prep":
		dispatchGetOnly(w, r, svc.prep, func(h PrepServicer) http.Handler {
			return handleGetPrep(h, personID)
		})
	default:
		writeAPIError(w, http.StatusNotFound, apiErrNotFound, "resource not found")
	}
}

// dispatchGetOnly enforces GET-only for a sub-resource and dispatches via a
// factory that builds the handler from the (possibly nil) service.
func dispatchGetOnly[S any](
	w http.ResponseWriter, r *http.Request,
	svc S, factory func(S) http.Handler,
) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet+", OPTIONS")
		writeAPIError(w, http.StatusMethodNotAllowed,
			apiErrBadRequest, "method "+r.Method+" not allowed")
		return
	}
	// Use the any-typed check to handle nil interface values.
	if any(svc) == nil {
		writeAPIError(w, http.StatusNotFound, apiErrNotFound, "resource not found")
		return
	}
	factory(svc).ServeHTTP(w, r)
}

// dispatchNotes dispatches GET and POST for /api/persons/{id}/notes.
// The allowed methods depend on whether the write service is wired.
func dispatchNotes(w http.ResponseWriter, r *http.Request, svc apiServices, personID string) {
	switch r.Method {
	case http.MethodGet:
		if svc.notes != nil {
			handleGetNotes(svc.notes, personID).ServeHTTP(w, r)
		} else {
			writeAPIError(w, http.StatusNotFound, apiErrNotFound, "resource not found")
		}
	case http.MethodPost:
		if svc.noteWrite != nil {
			handlePostNote(svc.listenerAddr, svc.noteWrite, personID).ServeHTTP(w, r)
		} else {
			// Note writes not configured — treat as method not allowed (endpoint exists but write is not wired).
			w.Header().Set("Allow", http.MethodGet+", OPTIONS")
			writeAPIError(w, http.StatusMethodNotAllowed,
				apiErrBadRequest, "method "+r.Method+" not allowed")
		}
	default:
		allowedMethods := http.MethodGet + ", " + http.MethodPost + ", OPTIONS"
		if svc.noteWrite == nil {
			allowedMethods = http.MethodGet + ", OPTIONS"
		}
		w.Header().Set("Allow", allowedMethods)
		writeAPIError(w, http.StatusMethodNotAllowed,
			apiErrBadRequest, "method "+r.Method+" not allowed")
	}
}

// dispatchGrowthAssessments dispatches POST for /api/persons/{id}/growth/{dim_id}/assessments.
// sub is the path segment after the person id, e.g. "growth/dim-x/assessments".
func dispatchGrowthAssessments(
	w http.ResponseWriter, r *http.Request,
	svc apiServices, personID, sub string,
) {
	// Extract dimension id: sub is "growth/<dimID>/assessments"
	rest := strings.TrimPrefix(sub, "growth/")
	dimID := strings.TrimSuffix(rest, "/assessments")
	dimID = strings.TrimSpace(dimID)
	if dimID == "" {
		writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "dimension id is required")
		return
	}

	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost+", OPTIONS")
		writeAPIError(w, http.StatusMethodNotAllowed,
			apiErrBadRequest, "method "+r.Method+" not allowed")
		return
	}

	if svc.growthWrite != nil {
		handlePostAssessment(svc.listenerAddr, svc.growthWrite, personID, dimID).ServeHTTP(w, r)
	} else {
		writeAPIError(w, http.StatusNotFound, apiErrNotFound, "resource not found")
	}
}

// handleListPersons returns a handler for GET /api/persons.
func handleListPersons(people PersonServicer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		persons, err := people.ListPersonSummaries(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to list persons")
			return
		}
		writeJSON(w, http.StatusOK, persons)
	})
}

// handleGetPersonByID returns a handler for GET /api/persons/{id}.
// It accepts a full UUID or any unique prefix (per TRD-CLI-009).
func handleGetPersonByID(people PersonServicer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ref := strings.TrimPrefix(r.URL.Path, "/api/persons/")
		ref = strings.TrimSpace(ref)
		if ref == "" {
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest, "person id is required")
			return
		}

		personID, err := people.ResolvePersonID(r.Context(), ref)
		if err != nil {
			writeResolveError(w, err, ref)
			return
		}

		profile, err := people.GetPersonProfile(r.Context(), personID)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to load person profile")
			return
		}
		if profile == nil {
			writeAPIError(w, http.StatusNotFound, apiErrNotFound,
				"person not found")
			return
		}

		writeJSON(w, http.StatusOK, profile)
	})
}

// writeResolveError maps a person resolution error to the appropriate HTTP status.
func writeResolveError(w http.ResponseWriter, err error, ref string) {
	var resErr *core.PersonResolutionError
	if errors.As(err, &resErr) {
		switch resErr.Kind {
		case core.PersonResolutionNotFound:
			writeAPIError(w, http.StatusNotFound, apiErrNotFound,
				"person "+ref+" was not found")
			return
		case core.PersonResolutionAmbiguous:
			writeAPIError(w, http.StatusBadRequest, apiErrBadRequest,
				"person reference "+ref+" is ambiguous")
			return
		}
	}
	writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
		"failed to resolve person id")
}
