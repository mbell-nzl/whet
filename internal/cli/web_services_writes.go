package cli

import (
	"context"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
)

// ---------------------------------------------------------------------------
// noteWriteAdapter satisfies web.NoteWriteServicer.
// ---------------------------------------------------------------------------

type noteWriteAdapter struct {
	svc        *core.NoteService
	personRepo db.PersonRepository
}

func newNoteWriteAdapter(app *App) *noteWriteAdapter {
	personRepo := db.NewPersonRepository(app.DB)
	return &noteWriteAdapter{
		svc: core.NewNoteService(
			personRepo,
			db.NewNoteRepository(app.DB),
			nil,
		),
		personRepo: personRepo,
	}
}

// AddNote creates a note for the given resolved person ID and returns a view DTO.
// The ID is already resolved by the subrouter; the name is fetched so that
// NoteService's internal resolver can match the person correctly.
func (a *noteWriteAdapter) AddNote(
	ctx context.Context,
	personID string,
	input core.AddNoteInput,
) (*core.NoteRecordView, error) {
	name, err := personNameFromID(ctx, a.personRepo, personID)
	if err != nil {
		return nil, err
	}
	input.PersonRef = name
	result, err := a.svc.AddNote(ctx, input)
	if err != nil {
		return nil, err
	}
	return noteRecordViewFromCoreResult(result), nil
}

// noteRecordViewFromCoreResult maps a NoteCreateResult to a NoteRecordView.
func noteRecordViewFromCoreResult(r *core.NoteCreateResult) *core.NoteRecordView {
	if r == nil || r.Note == nil {
		return nil
	}
	labels := append([]string(nil), r.Note.Labels...)
	refs := append([]string(nil), r.Note.References...)
	return &core.NoteRecordView{
		ID:         r.Note.ID,
		PersonID:   r.Note.PersonID,
		PersonName: r.Note.PersonName,
		Content:    r.Note.Content,
		Category:   r.Note.Category,
		Visibility: r.Note.Visibility,
		Labels:     labels,
		References: refs,
		CreatedAt:  r.Note.CreatedAt,
		UpdatedAt:  r.Note.UpdatedAt,
	}
}

// ---------------------------------------------------------------------------
// goalWriteAdapter satisfies web.GoalWriteServicer.
// GoalService.UpdateGoalStatus already matches the interface signature exactly.
// ---------------------------------------------------------------------------

type goalWriteAdapter struct {
	svc *core.GoalService
}

func newGoalWriteAdapter(app *App) *goalWriteAdapter {
	peopleRepo := db.NewPersonRepository(app.DB)
	return &goalWriteAdapter{
		svc: core.NewGoalService(peopleRepo, db.NewGoalRepository(app.DB)),
	}
}

// UpdateGoalStatus delegates directly to the core service.
func (a *goalWriteAdapter) UpdateGoalStatus(
	ctx context.Context,
	goalID string,
	status string,
	now time.Time,
) (*core.GoalView, error) {
	return a.svc.UpdateGoalStatus(ctx, goalID, status, now)
}

// ---------------------------------------------------------------------------
// actionWriteAdapter satisfies web.ActionWriteServicer.
// ActionService.UpdateActionStatus already matches the interface signature exactly.
// ---------------------------------------------------------------------------

type actionWriteAdapter struct {
	svc *core.ActionService
}

func newActionWriteAdapter(app *App) *actionWriteAdapter {
	peopleRepo := db.NewPersonRepository(app.DB)
	return &actionWriteAdapter{
		svc: core.NewActionService(peopleRepo, db.NewActionRepository(app.DB)),
	}
}

// UpdateActionStatus delegates directly to the core service.
func (a *actionWriteAdapter) UpdateActionStatus(
	ctx context.Context,
	actionID string,
	status string,
	now time.Time,
) (*core.ActionView, error) {
	return a.svc.UpdateActionStatus(ctx, actionID, status, now)
}

// ---------------------------------------------------------------------------
// growthWriteAdapter satisfies web.GrowthWriteServicer.
// ---------------------------------------------------------------------------

type growthWriteAdapter struct {
	svc *core.GrowthService
}

func newGrowthWriteAdapter(app *App) *growthWriteAdapter {
	return &growthWriteAdapter{svc: core.NewGrowthService(db.NewGrowthRepository(app.DB))}
}

// RecordAssessment delegates to the core service and maps the result to a view DTO.
func (a *growthWriteAdapter) RecordAssessment(
	ctx context.Context,
	input core.RecordAssessmentInput,
) (*core.GrowthAssessmentView, error) {
	assessment, err := a.svc.RecordAssessment(ctx, input)
	if err != nil {
		return nil, err
	}
	if assessment == nil {
		return nil, nil
	}
	return &core.GrowthAssessmentView{
		ID:          assessment.ID,
		PersonID:    assessment.PersonID,
		DimensionID: assessment.DimensionID,
		Rating:      assessment.Rating,
		Note:        assessment.Note,
		AssessedAt:  assessment.AssessedAt,
	}, nil
}
