package web

import (
	"net/http"
)

// handleGetStatus returns a handler for GET /api/status.
func handleGetStatus(status StatusServicer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		view, err := status.BuildStatus(r.Context())
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to build status")
			return
		}
		writeJSON(w, http.StatusOK, view)
	})
}
