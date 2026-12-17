package web

import (
	"net/http"
)

// handleGetPrep returns a handler for GET /api/persons/{id}/prep.
// personID is already resolved by the subrouter.
// Returns the PrepView DTO (structurally equivalent to whet prep <person> --json).
func handleGetPrep(prep PrepServicer, personID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		view, err := prep.PrepPerson(r.Context(), personID)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to build prep view")
			return
		}
		writeJSON(w, http.StatusOK, view)
	})
}
