package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

var validInitiativeStatuses = []string{"active", "completed", "paused", "abandoned"}

// CreateInitiativeInput holds user-supplied initiative creation fields.
type CreateInitiativeInput struct {
	Title       string
	Description string
	StartDate   string
	PersonRefs  []string
}

// InitiativeLookupKind classifies initiative view lookup failures.
type InitiativeLookupKind string

const (
	InitiativeLookupNotFound  InitiativeLookupKind = "not_found"
	InitiativeLookupAmbiguous InitiativeLookupKind = "ambiguous"
)

// InitiativeLookupCandidate describes a matching initiative for disambiguation.
type InitiativeLookupCandidate struct {
	ID     string
	Title  string
	Status string
}

// InitiativeLookupError carries structured initiative lookup failure details.
type InitiativeLookupError struct {
	Kind       InitiativeLookupKind
	Query      string
	Candidates []InitiativeLookupCandidate
}

func (e *InitiativeLookupError) Error() string {
	switch e.Kind {
	case InitiativeLookupAmbiguous:
		return fmt.Sprintf("initiative id prefix %q is ambiguous", e.Query)
	case InitiativeLookupNotFound:
		return fmt.Sprintf("initiative %q was not found", e.Query)
	default:
		return fmt.Sprintf("initiative %q could not be resolved", e.Query)
	}
}

// InitiativeService validates and shapes initiative workflows.
type InitiativeService struct {
	people      personResolverRepo
	initiatives db.InitiativeRepository
}

// NewInitiativeService creates an InitiativeService backed by repositories.
func NewInitiativeService(people db.PersonRepository, initiatives db.InitiativeRepository) *InitiativeService {
	return &InitiativeService{people: people, initiatives: initiatives}
}

// CreateInitiative resolves persons, validates input, and creates an initiative.
func (s *InitiativeService) CreateInitiative(
	ctx context.Context, input CreateInitiativeInput,
) (*InitiativeView, error) {
	title := strings.TrimSpace(input.Title)
	if title == "" {
		return nil, fmt.Errorf("title is required")
	}
	if len(input.PersonRefs) == 0 {
		return nil, fmt.Errorf("at least one person is required")
	}

	persons, err := s.resolvePersonRefs(ctx, input.PersonRefs)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	initiative := &db.Initiative{
		ID:          uuid.New().String(),
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Status:      "active",
		StartDate:   strings.TrimSpace(input.StartDate),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.initiatives.InsertInitiative(ctx, initiative); err != nil {
		return nil, fmt.Errorf("create initiative: %w", err)
	}
	for _, person := range persons {
		if err := s.initiatives.LinkInitiativeToPerson(ctx, initiative.ID, person.ID); err != nil {
			return nil, fmt.Errorf("link initiative to person: %w", err)
		}
	}
	return &InitiativeView{
		Initiative: initiativeRecordViewFromDB(initiative),
		Persons:    initiativePersonsFromDB(persons),
	}, nil
}

// GetInitiativeView returns an initiative with its linked persons.
func (s *InitiativeService) GetInitiativeView(ctx context.Context, id string) (*InitiativeView, error) {
	query := strings.TrimSpace(id)
	if query == "" {
		return nil, fmt.Errorf("initiative id is required")
	}
	resolvedID := query
	if len(query) < 36 {
		var err error
		resolvedID, err = s.initiatives.ResolveInitiativeID(ctx, query)
		if err != nil {
			return nil, s.mapInitiativeResolveError(ctx, query, err)
		}
	}
	initiative, err := s.initiatives.GetInitiative(ctx, resolvedID)
	if err != nil {
		return nil, fmt.Errorf("get initiative: %w", err)
	}
	if initiative == nil {
		return nil, &InitiativeLookupError{Kind: InitiativeLookupNotFound, Query: query}
	}
	persons, err := s.initiatives.ListPersonsForInitiative(ctx, initiative.ID)
	if err != nil {
		return nil, fmt.Errorf("list persons for initiative: %w", err)
	}
	return &InitiativeView{
		Initiative: initiativeRecordViewFromDB(initiative),
		Persons:    initiativePersonsFromDB(persons),
	}, nil
}

func (s *InitiativeService) mapInitiativeResolveError(
	ctx context.Context,
	query string,
	err error,
) error {
	// TODO: typed sentinel once db.resolveIDByPrefix exposes errors.Is-able kinds.
	switch message := err.Error(); {
	case strings.Contains(message, "not found"):
		return &InitiativeLookupError{Kind: InitiativeLookupNotFound, Query: query}
	case strings.Contains(message, "ambiguous"):
		candidates, candidateErr := s.loadInitiativeLookupCandidates(ctx, query)
		if candidateErr != nil {
			return fmt.Errorf("resolve initiative candidates: %w", candidateErr)
		}
		return &InitiativeLookupError{
			Kind:       InitiativeLookupAmbiguous,
			Query:      query,
			Candidates: candidates,
		}
	default:
		return fmt.Errorf("get initiative: %w", err)
	}
}

func (s *InitiativeService) loadInitiativeLookupCandidates(
	ctx context.Context,
	query string,
) ([]InitiativeLookupCandidate, error) {
	initiatives, err := s.initiatives.ListInitiativesByIDPrefix(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list initiative prefix matches: %w", err)
	}
	candidates := make([]InitiativeLookupCandidate, 0, len(initiatives))
	for _, initiative := range initiatives {
		candidates = append(candidates, InitiativeLookupCandidate{
			ID:     initiative.ID,
			Title:  initiative.Title,
			Status: initiative.Status,
		})
	}
	return candidates, nil
}

// UpdateStatus changes an initiative's status and optional end date.
func (s *InitiativeService) UpdateStatus(ctx context.Context, id, status, endDate string) (*InitiativeView, error) {
	status = strings.TrimSpace(status)
	if !isValidInitiativeStatus(status) {
		return nil, fmt.Errorf("invalid status %q: must be one of %s", status,
			strings.Join(validInitiativeStatuses, ", "))
	}
	view, err := s.GetInitiativeView(ctx, id)
	if err != nil {
		return nil, err
	}
	view.Initiative.Status = status
	view.Initiative.EndDate = strings.TrimSpace(endDate)
	view.Initiative.UpdatedAt = time.Now().UTC()
	if err := s.initiatives.UpdateInitiative(ctx, initiativeToDB(view.Initiative)); err != nil {
		return nil, fmt.Errorf("update initiative status: %w", err)
	}
	return view, nil
}

// LinkPerson adds a person to an existing initiative, ignoring duplicate links.
func (s *InitiativeService) LinkPerson(ctx context.Context, initiativeID, personRef string) (*InitiativeView, error) {
	view, err := s.GetInitiativeView(ctx, initiativeID)
	if err != nil {
		return nil, err
	}
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}
	if err := s.initiatives.LinkInitiativeToPerson(ctx, view.Initiative.ID, person.ID); err != nil {
		return nil, fmt.Errorf("link person to initiative: %w", err)
	}
	persons, err := s.initiatives.ListPersonsForInitiative(ctx, view.Initiative.ID)
	if err != nil {
		return nil, fmt.Errorf("list persons for initiative: %w", err)
	}
	view.Persons = initiativePersonsFromDB(persons)
	return view, nil
}

// ListInitiatives lists all initiatives, optionally filtered to a person reference.
// An empty personRef means no filter.
func (s *InitiativeService) ListInitiatives(ctx context.Context, personRef string) ([]*db.Initiative, error) {
	personID := ""
	if strings.TrimSpace(personRef) != "" {
		person, err := resolvePerson(ctx, s.people, personRef)
		if err != nil {
			return nil, err
		}
		personID = person.ID
	}
	initiatives, err := s.initiatives.ListInitiatives(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("list initiatives: %w", err)
	}
	return initiatives, nil
}

// ListInitiativesGroupedByStatus returns initiatives for a person, grouped by status.
func (s *InitiativeService) ListInitiativesGroupedByStatus(
	ctx context.Context, personID string,
) ([]InitiativeGroup, error) {
	initiatives, err := s.initiatives.ListInitiativesForPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("list initiatives for person: %w", err)
	}
	return groupInitiativesByStatus(initiatives), nil
}

// GetLinkedPersonIDs returns the person IDs linked to an initiative.
func (s *InitiativeService) GetLinkedPersonIDs(ctx context.Context, initiativeID string) ([]string, error) {
	persons, err := s.initiatives.ListPersonsForInitiative(ctx, initiativeID)
	if err != nil {
		return nil, fmt.Errorf("get linked person ids: %w", err)
	}
	ids := make([]string, 0, len(persons))
	for _, p := range persons {
		ids = append(ids, p.ID)
	}
	return ids, nil
}

func (s *InitiativeService) resolvePersonRefs(ctx context.Context, refs []string) ([]*db.Person, error) {
	seen := make(map[string]struct{})
	var persons []*db.Person
	for _, ref := range refs {
		person, err := resolvePerson(ctx, s.people, ref)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[person.ID]; ok {
			continue
		}
		seen[person.ID] = struct{}{}
		persons = append(persons, person)
	}
	return persons, nil
}

func isValidInitiativeStatus(status string) bool {
	for _, s := range validInitiativeStatuses {
		if s == status {
			return true
		}
	}
	return false
}

var initiativeStatusOrder = []string{"active", "paused", "completed", "abandoned"}

// GroupInitiativesByStatus is an exported helper used by the CLI layer.
func GroupInitiativesByStatus(initiatives []*db.Initiative) []InitiativeGroup {
	return groupInitiativesByStatus(initiatives)
}

func groupInitiativesByStatus(initiatives []*db.Initiative) []InitiativeGroup {
	byStatus := make(map[string][]*db.Initiative)
	for _, i := range initiatives {
		byStatus[i.Status] = append(byStatus[i.Status], i)
	}
	var groups []InitiativeGroup
	for _, status := range initiativeStatusOrder {
		if list, ok := byStatus[status]; ok {
			groups = append(groups, initiativeGroupFromDB(status, list))
		}
	}
	return groups
}

func initiativePersonsFromDB(persons []*db.Person) []*PersonRecordView {
	views := make([]*PersonRecordView, 0, len(persons))
	for _, person := range persons {
		views = append(views, personRecordViewFromDB(person))
	}
	return views
}

func initiativeToDB(view *InitiativeRecordView) *db.Initiative {
	if view == nil {
		return nil
	}
	return &db.Initiative{
		ID:          view.ID,
		Title:       view.Title,
		Description: view.Description,
		Status:      view.Status,
		StartDate:   view.StartDate,
		EndDate:     view.EndDate,
		CreatedAt:   view.CreatedAt,
		UpdatedAt:   view.UpdatedAt,
	}
}
