package core

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
)

var validAgendaStatuses = []string{"open", "raised", "deferred"}

// AddAgendaItemInput contains the user-supplied topic fields.
type AddAgendaItemInput struct {
	PersonRef string
	Content   string
}

// AgendaCreateResult returns the created topic plus its resolved person.
type AgendaCreateResult struct {
	Person *db.Person
	Item   *db.AgendaItem
}

// AgendaListView contains a person and their open/deferred topics.
type AgendaListView struct {
	Person *db.Person
	Items  []*db.AgendaItem
}

type agendaRepository interface {
	InsertAgendaItem(ctx context.Context, item *db.AgendaItem) error
	ListOpenAndDeferredAgendaItems(ctx context.Context, personID string) ([]*db.AgendaItem, error)
	GetAgendaItem(ctx context.Context, itemID string) (*db.AgendaItem, error)
	ResolveAgendaItemID(ctx context.Context, prefix string) (string, error)
	UpdateAgendaItem(ctx context.Context, item *db.AgendaItem) error
}

// AgendaService validates and shapes agenda-item workflows.
type AgendaService struct {
	people personResolverRepo
	items  agendaRepository
	now    func() time.Time
}

// NewAgendaService creates an AgendaService backed by repository interfaces.
func NewAgendaService(people personResolverRepo, items agendaRepository) *AgendaService {
	return newAgendaServiceWithClock(people, items, time.Now)
}

func newAgendaServiceWithClock(
	people personResolverRepo,
	items agendaRepository,
	now func() time.Time,
) *AgendaService {
	return &AgendaService{people: people, items: items, now: now}
}

// AddAgendaItem resolves a person reference, validates content, and stores a topic.
func (s *AgendaService) AddAgendaItem(ctx context.Context, input AddAgendaItemInput) (*AgendaCreateResult, error) {
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, err
	}
	content, err := normalizeAgendaContent(input.Content)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	item := &db.AgendaItem{
		ID:         uuid.New().String(),
		PersonID:   person.ID,
		PersonName: person.Name,
		Content:    content,
		Status:     "open",
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.items.InsertAgendaItem(ctx, item); err != nil {
		return nil, fmt.Errorf("create topic: %w", err)
	}
	return &AgendaCreateResult{Person: person, Item: item}, nil
}

// ListAgendaItems resolves a person reference and returns open/deferred topics.
func (s *AgendaService) ListAgendaItems(ctx context.Context, ref string) (*AgendaListView, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	items, err := s.ListOpenAndDeferred(ctx, person.ID)
	if err != nil {
		return nil, err
	}
	return &AgendaListView{Person: person, Items: items}, nil
}

// ListOpenAndDeferred returns a person's open and deferred agenda items.
func (s *AgendaService) ListOpenAndDeferred(ctx context.Context, personID string) ([]*db.AgendaItem, error) {
	trimmedID := strings.TrimSpace(personID)
	if trimmedID == "" {
		return nil, fmt.Errorf("person id is required")
	}
	items, err := s.items.ListOpenAndDeferredAgendaItems(ctx, trimmedID)
	if err != nil {
		return nil, fmt.Errorf("list topics: %w", err)
	}
	slices.SortFunc(items, compareAgendaItems)
	return items, nil
}

// UpdateAgendaStatus updates a topic status, validating allowed transitions.
func (s *AgendaService) UpdateAgendaStatus(ctx context.Context, itemID string, status string) (*db.AgendaItem, error) {
	item, err := s.loadAgendaItem(ctx, itemID)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeAgendaStatus(status)
	if err != nil {
		return nil, err
	}
	if item.Status == normalized {
		return item, nil
	}
	if !canTransitionAgendaStatus(item.Status, normalized) {
		return nil, fmt.Errorf("cannot change topic status from %s to %s", item.Status, normalized)
	}

	item.Status = normalized
	item.UpdatedAt = s.now().UTC()
	if err := s.items.UpdateAgendaItem(ctx, item); err != nil {
		return nil, fmt.Errorf("update topic status: %w", err)
	}
	return item, nil
}

func (s *AgendaService) loadAgendaItem(ctx context.Context, itemID string) (*db.AgendaItem, error) {
	trimmedID := strings.TrimSpace(itemID)
	if trimmedID == "" {
		return nil, fmt.Errorf("topic id is required")
	}
	if len(trimmedID) < 36 {
		resolvedID, err := s.items.ResolveAgendaItemID(ctx, trimmedID)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return nil, fmt.Errorf("topic %q was not found", trimmedID)
			}
			return nil, err
		}
		trimmedID = resolvedID
	}
	item, err := s.items.GetAgendaItem(ctx, trimmedID)
	if err != nil {
		return nil, fmt.Errorf("load topic: %w", err)
	}
	if item == nil {
		return nil, fmt.Errorf("topic %q was not found", trimmedID)
	}
	return item, nil
}

func normalizeAgendaContent(content string) (string, error) {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return "", fmt.Errorf("content is required")
	}
	return trimmed, nil
}

func normalizeAgendaStatus(status string) (string, error) {
	normalized := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(status)), "-", "_")
	if slices.Contains(validAgendaStatuses, normalized) {
		return normalized, nil
	}
	return "", fmt.Errorf("invalid topic status %q: must be open, raised, or deferred", status)
}

func canTransitionAgendaStatus(current string, next string) bool {
	switch current {
	case "open":
		return next == "raised" || next == "deferred"
	case "deferred":
		return next == "open" || next == "raised"
	default:
		return false
	}
}

func compareAgendaItems(left, right *db.AgendaItem) int {
	if cmp := left.CreatedAt.Compare(right.CreatedAt); cmp != 0 {
		return cmp
	}
	return strings.Compare(left.ID, right.ID)
}
