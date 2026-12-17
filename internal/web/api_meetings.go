package web

import (
	"net/http"
)

// handleGetMeetings returns a handler for GET /api/persons/{id}/meetings.
// personID is already resolved by the subrouter. Meetings are returned
// newest-first per Design §5.4 default sort (the repository guarantees this).
func handleGetMeetings(meetings MeetingServicer, personID string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		list, err := meetings.ListPersonMeetings(r.Context(), personID)
		if err != nil {
			writeAPIError(w, http.StatusInternalServerError, apiErrInternalError,
				"failed to list meetings")
			return
		}
		writeJSON(w, http.StatusOK, list)
	})
}
