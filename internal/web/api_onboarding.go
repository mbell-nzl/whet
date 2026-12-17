package web

import (
	"net/http"
)

// handleGetOnboarding returns a handler for GET /api/persons/{id}/onboarding.
// personID is already resolved by the subrouter.
//
// Empty-state: when the person has no active plan the response body is the
// JSON literal null with a 200 status. This is consistent with Go's json.Marshal
// behaviour for a nil pointer and clearly communicates "no plan" to clients
// without requiring a separate 404 (which would be ambiguous with "person not found").
func handleGetOnboarding(onboarding OnboardingServicer, personID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		progress, err := onboarding.GetPersonOnboardingProgress(r.Context(), personID)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to load onboarding progress")
			return
		}
		// progress is nil when no active plan exists — writeJSON encodes nil pointers as null.
		writeJSON(w, http.StatusOK, progress)
	})
}
