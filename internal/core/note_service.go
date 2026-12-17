package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

var validNoteCategories = []string{
	"observation",
	"win",
	"concern",
	"feedback",
	"follow_up",
}

// NoteFilterParams contains optional API-boundary filters for listing notes.
// All fields are optional; zero values mean "no filter for this field".
type NoteFilterParams struct {
	Since      *time.Time
	Until      *time.Time
	Category   string
	Visibility string
}

// AddNoteInput contains the user-supplied note creation fields.
type AddNoteInput struct {
	PersonRef     string
	InitiativeRef string
	Content       string
	Category      string
	Visibility    string
	Labels        []string
	References    []string
	CreatedAt     *time.Time
}

// NoteCreateResult is the created note plus its resolved person.
type NoteCreateResult struct {
	Person *db.Person
	Note   *db.Note
}

// SearchNotesInput contains optional conjunctive search filters.
type SearchNotesInput struct {
	Query      string
	PersonRef  string
	Label      string
	Category   string
	Visibility string
	From       *time.Time
	To         *time.Time
}

// NoteSearchFilters contains the normalized filters used for a search.
type NoteSearchFilters struct {
	Query      string
	PersonID   string
	PersonName string
	Label      string
	Category   string
	Visibility string
	From       *time.Time
	To         *time.Time
}

// NoteSearchResult contains the applied filters and matching notes.
type NoteSearchResult struct {
	Filters NoteSearchFilters
	Notes   []*NoteRecordView
}

// initiativePersonProvider resolves linked persons for an initiative.
type initiativePersonProvider interface {
	GetLinkedPersonIDs(ctx context.Context, initiativeID string) ([]string, error)
}

// NoteService validates and shapes person-associated note workflows.
type NoteService struct {
	people      personResolverRepo
	notes       db.NoteRepository
	initiatives initiativePersonProvider
}

// NewNoteService creates a NoteService backed by repository interfaces.
// initiatives may be nil when initiative-linked notes are not needed.
func NewNoteService(
	people db.PersonRepository, notes db.NoteRepository, initiatives initiativePersonProvider,
) *NoteService {
	return &NoteService{people: people, notes: notes, initiatives: initiatives}
}

// AddNote resolves a person or initiative reference, validates note fields, and stores the note.
// For initiative-linked notes the note is fanned out to all persons linked to the initiative.
func (s *NoteService) AddNote(ctx context.Context, input AddNoteInput) (*NoteCreateResult, error) {
	if strings.TrimSpace(input.InitiativeRef) != "" {
		return s.addInitiativeNote(ctx, input)
	}
	if strings.TrimSpace(input.PersonRef) == "" {
		return nil, fmt.Errorf("person or initiative is required")
	}
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, err
	}
	note, err := buildNote(input)
	if err != nil {
		return nil, err
	}
	if err := s.notes.InsertPersonNote(ctx, note, person.ID); err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}
	return &NoteCreateResult{Person: person, Note: note}, nil
}

func (s *NoteService) addInitiativeNote(ctx context.Context, input AddNoteInput) (*NoteCreateResult, error) {
	if s.initiatives == nil {
		return nil, fmt.Errorf("initiative support not configured")
	}
	initiativeID := strings.TrimSpace(input.InitiativeRef)
	personIDs, err := s.initiatives.GetLinkedPersonIDs(ctx, initiativeID)
	if err != nil {
		return nil, fmt.Errorf("get linked persons: %w", err)
	}
	if len(personIDs) == 0 {
		return nil, fmt.Errorf("initiative %q was not found or has no linked persons", initiativeID)
	}
	note, err := buildNote(input)
	if err != nil {
		return nil, err
	}
	if err := s.notes.InsertInitiativeNote(ctx, note, initiativeID, personIDs); err != nil {
		return nil, fmt.Errorf("create initiative note: %w", err)
	}
	return &NoteCreateResult{Note: note}, nil
}

// LoadPersonNotesView resolves a person reference, bundles the person record
// with the newest-first notes list, and returns a PersonNotesView.
// This is the CLI-rendering helper used when the caller needs both the resolved
// person and the full note list for human or JSON output. Ref may be a name,
// prefix, or full UUID.
func (s *NoteService) LoadPersonNotesView(ctx context.Context, ref string) (*PersonNotesView, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	notes, err := s.notes.ListNotesByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	views := make([]*NoteRecordView, 0, len(notes))
	for _, note := range notes {
		views = append(views, noteRecordViewFromDB(note))
	}
	return &PersonNotesView{Person: personRecordViewFromDB(person), Notes: views}, nil
}

// ListPersonNotes returns newest-first notes for an already-resolved person id
// with optional filters. This is the canonical id-based, filter-aware listing
// method shared by the web API and any other caller that has already resolved
// the person identifier. No ref resolution is performed.
func (s *NoteService) ListPersonNotes(
	ctx context.Context,
	personID string,
	params NoteFilterParams,
) ([]*NoteRecordView, error) {
	notes, err := s.notes.SearchNotes(ctx, db.NoteSearchParams{
		PersonID:   personID,
		Category:   params.Category,
		Visibility: params.Visibility,
		From:       derefTime(params.Since),
		To:         derefTime(params.Until),
	})
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return noteRecordViewsFromDB(notes), nil
}

// ViewNote returns a single note by id.
func (s *NoteService) ViewNote(ctx context.Context, noteID string) (*NoteView, error) {
	trimmedID := strings.TrimSpace(noteID)
	if trimmedID == "" {
		return nil, fmt.Errorf("note id is required")
	}
	if len(trimmedID) < 36 {
		resolvedID, err := s.notes.ResolveNoteID(ctx, trimmedID)
		if err != nil {
			return nil, fmt.Errorf("view note: %w", err)
		}
		trimmedID = resolvedID
	}
	note, err := s.notes.GetNote(ctx, trimmedID)
	if err != nil {
		return nil, fmt.Errorf("view note: %w", err)
	}
	if note == nil {
		return nil, fmt.Errorf("note %q was not found", trimmedID)
	}
	return &NoteView{Note: noteRecordViewFromDB(note)}, nil
}

// LoadRecentNotesForPerson returns up to limit newest-first notes for a person id.
func (s *NoteService) LoadRecentNotesForPerson(
	ctx context.Context,
	personID string,
	limit int,
) ([]*NoteRecordView, error) {
	notes, err := s.notes.ListNotesByPerson(ctx, personID)
	if err != nil {
		return nil, fmt.Errorf("load recent notes: %w", err)
	}
	if limit <= 0 || len(notes) <= limit {
		return noteRecordViewsFromDB(notes), nil
	}
	return noteRecordViewsFromDB(notes[:limit]), nil
}

// SearchNotes resolves search filters and returns newest-first matching notes.
func (s *NoteService) SearchNotes(ctx context.Context, input SearchNotesInput) (*NoteSearchResult, error) {
	filters, err := s.buildSearchFilters(ctx, input)
	if err != nil {
		return nil, err
	}
	notes, err := s.notes.SearchNotes(ctx, db.NoteSearchParams{
		Query:      filters.Query,
		PersonID:   filters.PersonID,
		Label:      filters.Label,
		Category:   filters.Category,
		Visibility: filters.Visibility,
		From:       derefTime(filters.From),
		To:         derefTime(filters.To),
	})
	if err != nil {
		return nil, fmt.Errorf("search notes: %w", err)
	}
	return &NoteSearchResult{Filters: filters, Notes: noteRecordViewsFromDB(notes)}, nil
}

func buildNote(input AddNoteInput) (*db.Note, error) {
	content, err := normalizeNoteContent(input.Content)
	if err != nil {
		return nil, err
	}
	category, err := normalizeNoteCategory(input.Category)
	if err != nil {
		return nil, err
	}
	visibility, err := normalizeNoteVisibility(input.Visibility)
	if err != nil {
		return nil, err
	}
	labels := normalizeLabels(input.Labels)
	references, err := normalizeReferences(input.References)
	if err != nil {
		return nil, err
	}

	now := noteTimestamp(input.CreatedAt)
	return &db.Note{
		ID:         uuid.New().String(),
		Content:    content,
		Category:   category,
		Visibility: visibility,
		Labels:     labels,
		References: references,
		CreatedAt:  now,
		UpdatedAt:  now,
	}, nil
}

func noteTimestamp(createdAt *time.Time) time.Time {
	if createdAt == nil {
		return time.Now().UTC()
	}
	return createdAt.UTC()
}

func normalizeNoteContent(content string) (string, error) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return "", fmt.Errorf("content is required")
	}
	return trimmed, nil
}

func normalizeNoteCategory(category string) (string, error) {
	trimmed := strings.TrimSpace(category)
	if trimmed == "" {
		return "", nil
	}
	normalized := strings.ReplaceAll(strings.ToLower(trimmed), "-", "_")
	for _, candidate := range validNoteCategories {
		if normalized == candidate {
			return normalized, nil
		}
	}
	return "", fmt.Errorf("invalid category %q: must be one of observation, win, concern, feedback, follow-up", trimmed)
}

func normalizeNoteVisibility(visibility string) (string, error) {
	trimmed := strings.ToLower(strings.TrimSpace(visibility))
	if trimmed == "" {
		return "private", nil
	}
	if trimmed != "private" && trimmed != "shareable" {
		return "", fmt.Errorf("invalid visibility %q: must be private or shareable", visibility)
	}
	return trimmed, nil
}

func normalizeLabels(labels []string) []string {
	seen := make(map[string]struct{})
	var normalized []string
	for _, label := range labels {
		trimmed := strings.TrimSpace(label)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		normalized = append(normalized, trimmed)
	}
	return normalized
}

func normalizeReferences(refs []string) ([]string, error) {
	normalized := make([]string, 0, len(refs))
	for _, ref := range refs {
		trimmed := strings.TrimSpace(ref)
		if trimmed == "" {
			return nil, fmt.Errorf("reference URL is required")
		}
		normalized = append(normalized, trimmed)
	}
	return normalized, nil
}

func (s *NoteService) buildSearchFilters(ctx context.Context, input SearchNotesInput) (NoteSearchFilters, error) {
	filters := NoteSearchFilters{
		Query: strings.TrimSpace(input.Query),
		Label: strings.TrimSpace(input.Label),
		From:  input.From,
		To:    input.To,
	}
	category, err := normalizeNoteCategory(input.Category)
	if err != nil {
		return NoteSearchFilters{}, err
	}
	filters.Category = category
	visibility, err := normalizeSearchVisibility(input.Visibility)
	if err != nil {
		return NoteSearchFilters{}, err
	}
	filters.Visibility = visibility
	if filters.From != nil && filters.To != nil && filters.From.After(*filters.To) {
		return NoteSearchFilters{}, fmt.Errorf("--from must be on or before --to")
	}
	if strings.TrimSpace(input.PersonRef) != "" {
		person, err := resolvePerson(ctx, s.people, input.PersonRef)
		if err != nil {
			return NoteSearchFilters{}, err
		}
		filters.PersonID = person.ID
		filters.PersonName = person.Name
	}
	if !hasNoteSearchCriteria(filters) {
		return NoteSearchFilters{}, fmt.Errorf("search query or at least one filter is required")
	}
	return filters, nil
}

func normalizeSearchVisibility(visibility string) (string, error) {
	if strings.TrimSpace(visibility) == "" {
		return "", nil
	}
	return normalizeNoteVisibility(visibility)
}

func hasNoteSearchCriteria(filters NoteSearchFilters) bool {
	return filters.Query != "" ||
		filters.PersonID != "" ||
		filters.Label != "" ||
		filters.Category != "" ||
		filters.Visibility != "" ||
		filters.From != nil ||
		filters.To != nil
}

func derefTime(value *time.Time) time.Time {
	if value == nil {
		return time.Time{}
	}
	return *value
}
