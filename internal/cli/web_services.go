package cli

import (
	"context"
	"fmt"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
)

// ---------------------------------------------------------------------------
// PersonAdapter satisfies web.PersonServicer.
// It wraps PersonService (for name/prefix resolution and listing),
// PersonRepository (for direct ID lookups), and ProfileAssembler
// (for full profile construction).
// ---------------------------------------------------------------------------

type personAdapter struct {
	svc        *core.PersonService
	assembler  *core.ProfileAssembler
	personRepo db.PersonRepository
}

func newPersonAdapter(app *App) *personAdapter {
	peopleRepo := db.NewPersonRepository(app.DB)
	return &personAdapter{
		svc:        core.NewPersonService(peopleRepo),
		personRepo: peopleRepo,
		assembler: core.NewProfileAssembler(
			peopleRepo,
			db.NewGoalRepository(app.DB),
			db.NewActionRepository(app.DB),
			db.NewNoteRepository(app.DB),
			db.NewInitiativeRepository(app.DB),
			db.NewContextRepository(app.DB),
			db.NewOnboardingRepository(app.DB),
		),
	}
}

// ListPersonSummaries returns all non-self active persons as PersonRecordViews.
func (a *personAdapter) ListPersonSummaries(ctx context.Context) ([]*core.PersonRecordView, error) {
	groups, err := a.svc.ListPersons(ctx, false)
	if err != nil {
		return nil, err
	}
	var views []*core.PersonRecordView
	for _, g := range groups {
		for _, p := range g.Persons {
			views = append(views, personRecordViewFromDB(p))
		}
	}
	if views == nil {
		views = []*core.PersonRecordView{}
	}
	return views, nil
}

// personRecordViewFromDB converts a db.Person to a core.PersonRecordView.
// This mirrors the unexported core.personRecordViewFromDB mapper.
func personRecordViewFromDB(p *db.Person) *core.PersonRecordView {
	if p == nil {
		return nil
	}
	return &core.PersonRecordView{
		ID:                 p.ID,
		Name:               p.Name,
		Role:               p.Role,
		Level:              p.Level,
		Relationship:       p.Relationship,
		StartDate:          p.StartDate,
		Status:             p.Status,
		NextMeetingAt:      p.NextMeetingAt,
		MeetingCadenceDays: p.MeetingCadenceDays,
		CreatedAt:          p.CreatedAt,
		UpdatedAt:          p.UpdatedAt,
	}
}

// GetPersonProfile returns the full profile view for the given person ID.
func (a *personAdapter) GetPersonProfile(ctx context.Context, personID string) (*core.PersonProfileView, error) {
	return a.assembler.GetProfile(ctx, personID)
}

// ResolvePersonID resolves a name, prefix, or full UUID to a person ID.
// When ref is a full UUID (≥ 36 chars) it looks up by ID rather than name.
// For shorter refs, PersonService.ResolvePerson handles name/prefix matching.
func (a *personAdapter) ResolvePersonID(ctx context.Context, ref string) (string, error) {
	if len(ref) >= 36 {
		// Try direct UUID lookup first to avoid mismatching against names.
		persons, err := a.personRepo.ListPersons(ctx, true)
		if err != nil {
			return "", fmt.Errorf("resolve person id: %w", err)
		}
		for _, p := range persons {
			if p.ID == ref {
				return p.ID, nil
			}
		}
		// Check self record.
		self, err := a.personRepo.GetPersonByRelationship(ctx, "self")
		if err != nil {
			return "", fmt.Errorf("resolve person id: %w", err)
		}
		if self != nil && self.ID == ref {
			return self.ID, nil
		}
		return "", &core.PersonResolutionError{
			Kind:  core.PersonResolutionNotFound,
			Query: ref,
		}
	}
	// Name or short-prefix resolution.
	person, err := a.svc.ResolvePerson(ctx, ref)
	if err != nil {
		return "", err
	}
	return person.ID, nil
}

// ---------------------------------------------------------------------------
// noteAdapter satisfies web.NoteServicer.
// ---------------------------------------------------------------------------

type noteAdapter struct {
	svc *core.NoteService
}

func newNoteAdapter(app *App) *noteAdapter {
	return &noteAdapter{
		svc: core.NewNoteService(
			db.NewPersonRepository(app.DB),
			db.NewNoteRepository(app.DB),
			nil, // initiative support not required for listing
		),
	}
}

// ListPersonNotes returns filtered notes for the given resolved person ID.
func (a *noteAdapter) ListPersonNotes(
	ctx context.Context,
	personID string,
	params core.NoteFilterParams,
) ([]*core.NoteRecordView, error) {
	return a.svc.ListPersonNotes(ctx, personID, params)
}

// ---------------------------------------------------------------------------
// meetingAdapter satisfies web.MeetingServicer.
// ---------------------------------------------------------------------------

type meetingAdapter struct {
	svc *core.MeetingService
}

func newMeetingAdapter(app *App) *meetingAdapter {
	return &meetingAdapter{svc: newMeetingService(app)}
}

// ListPersonMeetings returns newest-first meetings for the given resolved person ID.
func (a *meetingAdapter) ListPersonMeetings(
	ctx context.Context,
	personID string,
) ([]*core.MeetingHistoryEntry, error) {
	return a.svc.ListMeetingsForPersonID(ctx, personID)
}

// ---------------------------------------------------------------------------
// growthAdapter satisfies web.GrowthServicer.
// ---------------------------------------------------------------------------

type growthAdapter struct {
	svc *core.GrowthService
}

func newGrowthAdapter(app *App) *growthAdapter {
	return &growthAdapter{svc: core.NewGrowthService(db.NewGrowthRepository(app.DB))}
}

// GetPersonGrowthProfile returns the growth profile for the given person ID.
func (a *growthAdapter) GetPersonGrowthProfile(
	ctx context.Context,
	personID string,
) (*core.GrowthProfileView, error) {
	return a.svc.GetGrowthProfile(ctx, personID)
}

// ---------------------------------------------------------------------------
// onboardingAdapter satisfies web.OnboardingServicer.
// ---------------------------------------------------------------------------

type onboardingAdapter struct {
	svc *core.OnboardingService
}

func newOnboardingAdapter(app *App) *onboardingAdapter {
	repo := db.NewOnboardingRepository(app.DB)
	return &onboardingAdapter{
		svc: core.NewOnboardingService(
			db.NewPersonRepository(app.DB),
			repo,
			db.NewNoteRepository(app.DB),
		),
	}
}

// GetPersonOnboardingProgress returns the active onboarding progress for the given person ID.
func (a *onboardingAdapter) GetPersonOnboardingProgress(
	ctx context.Context,
	personID string,
) (*core.OnboardingProgressView, error) {
	return a.svc.GetActivePlanProgress(ctx, personID, time.Now())
}

// ---------------------------------------------------------------------------
// prepAdapter satisfies web.PrepServicer.
// ---------------------------------------------------------------------------

type prepAdapter struct {
	svc        *core.PrepService
	personRepo db.PersonRepository
}

func newPrepAdapter(app *App) *prepAdapter {
	return &prepAdapter{
		svc:        newPrepService(app),
		personRepo: db.NewPersonRepository(app.DB),
	}
}

// PrepPerson returns the prep view for the given resolved person ID.
// The ID is already resolved by the subrouter; the name is fetched so that
// PrepService's internal resolver can match the person correctly.
func (a *prepAdapter) PrepPerson(
	ctx context.Context,
	personID string,
) (*core.PrepView, error) {
	name, err := personNameFromID(ctx, a.personRepo, personID)
	if err != nil {
		return nil, err
	}
	return a.svc.PrepPerson(ctx, name)
}

// ---------------------------------------------------------------------------
// personNameFromID is a shared helper that maps an already-resolved person ID
// to the person's display name. It is used by adapters whose underlying core
// service uses name-based resolution (PrepService, NoteService write path).
// Searches non-self persons first, then falls back to the self record.
// Returns a PersonResolutionError(NotFound) when no match exists.
// ---------------------------------------------------------------------------

func personNameFromID(ctx context.Context, repo db.PersonRepository, personID string) (string, error) {
	persons, err := repo.ListPersons(ctx, true)
	if err != nil {
		return "", fmt.Errorf("resolve person name: %w", err)
	}
	for _, p := range persons {
		if p.ID == personID {
			return p.Name, nil
		}
	}
	self, err := repo.GetPersonByRelationship(ctx, "self")
	if err != nil {
		return "", fmt.Errorf("resolve person name: %w", err)
	}
	if self != nil && self.ID == personID {
		return self.Name, nil
	}
	return "", &core.PersonResolutionError{
		Kind:  core.PersonResolutionNotFound,
		Query: personID,
	}
}
