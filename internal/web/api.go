package web

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
)

// Error code vocabulary for the uniform error response shape.
const (
	apiErrNotFound      = "not_found"
	apiErrBadRequest    = "bad_request"
	apiErrInternalError = "internal_error"
)

// apiErrorEnvelope is the uniform JSON error shape: {"error":{"code":"...","message":"..."}}.
type apiErrorEnvelope struct {
	Error apiErrorBody `json:"error"`
}

type apiErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PersonServicer is the web-layer interface for person queries.
type PersonServicer interface {
	ListPersonSummaries(ctx context.Context) ([]*core.PersonRecordView, error)
	GetPersonProfile(ctx context.Context, personID string) (*core.PersonProfileView, error)
	ResolvePersonID(ctx context.Context, ref string) (string, error)
}

// StatusServicer is the web-layer interface for the status dashboard.
type StatusServicer interface {
	BuildStatus(ctx context.Context) (*core.StatusView, error)
}

// NoteServicer is the web-layer interface for per-person note queries.
type NoteServicer interface {
	ListPersonNotes(ctx context.Context, personID string, params core.NoteFilterParams) ([]*core.NoteRecordView, error)
}

// MeetingServicer is the web-layer interface for per-person meeting history.
type MeetingServicer interface {
	ListPersonMeetings(ctx context.Context, personID string) ([]*core.MeetingHistoryEntry, error)
}

// GrowthServicer is the web-layer interface for per-person growth profiles.
type GrowthServicer interface {
	GetPersonGrowthProfile(ctx context.Context, personID string) (*core.GrowthProfileView, error)
}

// OnboardingServicer is the web-layer interface for per-person onboarding progress.
type OnboardingServicer interface {
	GetPersonOnboardingProgress(ctx context.Context, personID string) (*core.OnboardingProgressView, error)
}

// PrepServicer is the web-layer interface for per-person prep views.
type PrepServicer interface {
	PrepPerson(ctx context.Context, personID string) (*core.PrepView, error)
}

// NoteWriteServicer is the web-layer interface for note creation.
// AddNote accepts a pre-resolved personID and note input and returns the created
// note as a view DTO. Validation is delegated to the core service.
type NoteWriteServicer interface {
	AddNote(ctx context.Context, personID string, input core.AddNoteInput) (*core.NoteRecordView, error)
}

// GoalWriteServicer is the web-layer interface for goal status updates.
type GoalWriteServicer interface {
	UpdateGoalStatus(ctx context.Context, goalID string, status string, now time.Time) (*core.GoalView, error)
}

// ActionWriteServicer is the web-layer interface for action status updates.
type ActionWriteServicer interface {
	UpdateActionStatus(ctx context.Context, actionID string, status string, now time.Time) (*core.ActionView, error)
}

// GrowthWriteServicer is the web-layer interface for recording growth assessments.
// RecordAssessment returns a view DTO so the web layer does not depend on db types.
type GrowthWriteServicer interface {
	RecordAssessment(ctx context.Context, input core.RecordAssessmentInput) (*core.GrowthAssessmentView, error)
}

// apiServices bundles all service dependencies for the API handlers.
// listenerAddr is a function that returns the current bound address (host:port)
// for the CSRF origin guard; it is called at request time, not registration time.
type apiServices struct {
	people       PersonServicer
	status       StatusServicer
	notes        NoteServicer
	meetings     MeetingServicer
	growth       GrowthServicer
	onboarding   OnboardingServicer
	prep         PrepServicer
	noteWrite    NoteWriteServicer
	goalWrite    GoalWriteServicer
	actionWrite  ActionWriteServicer
	growthWrite  GrowthWriteServicer
	listenerAddr func() string
}

// registerAPIHandlers registers all /api/ routes on the given mux.
func registerAPIHandlers(mux *http.ServeMux, svc apiServices) {
	mux.Handle("/api/persons", withPanicRecovery(allowMethods(
		http.MethodGet,
		handleListPersons(svc.people),
	)))
	mux.Handle("/api/persons/", withPanicRecovery(
		handlePersonSubrouter(svc),
	))
	mux.Handle("/api/status", withPanicRecovery(allowMethods(
		http.MethodGet,
		handleGetStatus(svc.status),
	)))
	if svc.goalWrite != nil {
		mux.Handle("/api/goals/", withPanicRecovery(allowMethods(
			http.MethodPatch,
			csrfGuard(svc.listenerAddr, handlePatchGoalStatus(svc.goalWrite)),
		)))
	}
	if svc.actionWrite != nil {
		mux.Handle("/api/actions/", withPanicRecovery(allowMethods(
			http.MethodPatch,
			csrfGuard(svc.listenerAddr, handlePatchActionStatus(svc.actionWrite)),
		)))
	}
}

// allowMethods wraps a handler so that only the given HTTP method is accepted.
// Other methods receive a 405 with an Allow header.
func allowMethods(method string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method+", OPTIONS")
			writeAPIError(w, http.StatusMethodNotAllowed,
				apiErrBadRequest, fmt.Sprintf("method %s not allowed", r.Method))
			return
		}
		next.ServeHTTP(w, r)
	})
}

// withPanicRecovery wraps a handler with panic recovery that logs and returns 500.
func withPanicRecovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("web: panic recovered: %v\n%s", rec, debug.Stack())
				writeAPIError(w, http.StatusInternalServerError,
					apiErrInternalError, "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// writeJSON serializes v as JSON and writes it with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("web: json encode error: %v", err)
	}
}

// writeAPIError writes a uniform error JSON response.
func writeAPIError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, apiErrorEnvelope{
		Error: apiErrorBody{Code: code, Message: message},
	})
}
