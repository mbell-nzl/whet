package web

import (
	"net/http"
)

// handleGetGrowth returns a handler for GET /api/persons/{id}/growth.
// personID is already resolved by the subrouter.
// Returns the GrowthProfileView DTO (same shape as whet growth view <person> --json).
func handleGetGrowth(growth GrowthServicer, personID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		profile, err := growth.GetPersonGrowthProfile(r.Context(), personID)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to load growth profile")
			return
		}
		writeJSON(w, http.StatusOK, profile)
	})
}
