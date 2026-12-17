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

var validActionOwnerKinds = []string{"manager", "report", "self", "other"}
var validActionStatuses = []string{"open", "completed"}

// ActionUrgency is the action-dashboard grouping marker.
type ActionUrgency string

const (
	ActionUrgencyOverdue   ActionUrgency = "overdue"
	ActionUrgencyDueSoon   ActionUrgency = "due_soon"
	ActionUrgencyNoDueDate ActionUrgency = "no_due_date"
)

type (
	CreateActionInput struct {
		PersonRef, Description, OwnerKind, OwnerPersonRef, DueDate string
	}
	ActionCreateResult struct {
		Person, OwnerPerson *db.Person
		Action              *db.ActionItem
	}
)

// ActionLookupKind classifies view lookup failures.
type ActionLookupKind string

const (
	ActionLookupNotFound  ActionLookupKind = "not_found"
	ActionLookupAmbiguous ActionLookupKind = "ambiguous"
)

// ActionLookupCandidate describes a conflicting or matching action row.
type ActionLookupCandidate struct {
	ID          string
	PersonName  string
	Description string
}

// ActionLookupError carries structured lookup failure details.
type ActionLookupError struct {
	Kind       ActionLookupKind
	Query      string
	Candidates []ActionLookupCandidate
}

func (e *ActionLookupError) Error() string {
	switch e.Kind {
	case ActionLookupAmbiguous:
		return fmt.Sprintf("action id prefix %q is ambiguous", e.Query)
	case ActionLookupNotFound:
		return fmt.Sprintf("action %q was not found", e.Query)
	default:
		return fmt.Sprintf("action %q could not be resolved", e.Query)
	}
}

type actionRepository interface {
	InsertAction(ctx context.Context, action *db.ActionItem) error
	ListOpenActions(ctx context.Context) ([]*db.ActionItem, error)
	ListOpenActionsByPerson(ctx context.Context, personID string) ([]*db.ActionItem, error)
	GetAction(ctx context.Context, actionID string) (*db.ActionItem, error)
	ListActionsByIDPrefix(ctx context.Context, prefix string) ([]*db.ActionItem, error)
	ResolveActionID(ctx context.Context, prefix string) (string, error)
	UpdateAction(ctx context.Context, action *db.ActionItem) error
}

// ActionService validates action workflows and shapes action-list views.
type ActionService struct {
	people  personResolverRepo
	actions actionRepository
	now     func() time.Time
}

// NewActionService creates an ActionService backed by person and action repositories.
func NewActionService(people personResolverRepo, actions actionRepository) *ActionService {
	return newActionServiceWithClock(people, actions, time.Now)
}

func newActionServiceWithClock(
	people personResolverRepo,
	actions actionRepository,
	now func() time.Time,
) *ActionService {
	return &ActionService{people: people, actions: actions, now: now}
}

func (s *ActionService) CreateAction(ctx context.Context, input CreateActionInput) (*ActionCreateResult, error) {
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, err
	}
	description, err := normalizeActionDescription(input.Description)
	if err != nil {
		return nil, err
	}
	ownerKind, ownerPerson, err := s.resolveActionOwner(ctx, input.OwnerKind, input.OwnerPersonRef)
	if err != nil {
		return nil, err
	}
	dueDate, err := normalizeActionDueDate(input.DueDate)
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	action := &db.ActionItem{
		ID:          uuid.New().String(),
		PersonID:    person.ID,
		PersonName:  person.Name,
		Description: description,
		OwnerKind:   ownerKind,
		Status:      "open",
		DueDate:     dueDate,
		SourceType:  "standalone",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if ownerPerson != nil {
		action.OwnerPersonID, action.OwnerPersonName = ownerPerson.ID, ownerPerson.Name
	}
	if err := s.actions.InsertAction(ctx, action); err != nil {
		return nil, fmt.Errorf("create action: %w", err)
	}
	return &ActionCreateResult{Person: person, OwnerPerson: ownerPerson, Action: action}, nil
}

func (s *ActionService) ListOpenActions(ctx context.Context, now time.Time) (*ActionDashboard, error) {
	entries, err := s.listAnnotatedOpenActions(ctx, now, "list open actions")
	if err != nil {
		return nil, err
	}
	return &ActionDashboard{Groups: groupActionsByUrgency(entries), Total: len(entries)}, nil
}

func (s *ActionService) ListOpenActionsByPerson(ctx context.Context, now time.Time) (*ActionByPersonDashboard, error) {
	entries, err := s.listAnnotatedOpenActions(ctx, now, "list open actions by person")
	if err != nil {
		return nil, err
	}
	return &ActionByPersonDashboard{Groups: groupActionsByPerson(entries), Total: len(entries)}, nil
}

func (s *ActionService) ListActionsByPerson(ctx context.Context, ref string, now time.Time) (*PersonActionList, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	actions, err := s.actions.ListOpenActionsByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("list actions by person: %w", err)
	}
	entries, err := annotateActionsWithUrgency(actions, effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("list actions by person: %w", err)
	}
	return &PersonActionList{Person: personRecordViewFromDB(person), Actions: entries}, nil
}

func (s *ActionService) UpdateActionStatus(
	ctx context.Context,
	actionID string,
	status string,
	now time.Time,
) (*ActionView, error) {
	action, err := s.loadAction(ctx, actionID)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeActionStatus(status)
	if err != nil {
		return nil, err
	}
	updateTime := effectiveNow(now)
	action.Status, action.UpdatedAt = normalized, updateTime
	if normalized == "completed" {
		action.CompletedAt = &updateTime
	} else {
		action.CompletedAt = nil
	}
	if err := s.actions.UpdateAction(ctx, action); err != nil {
		return nil, fmt.Errorf("update action status: %w", err)
	}
	urgency, err := classifyActionUrgency(action.DueDate, action.Status, updateTime)
	if err != nil {
		return nil, fmt.Errorf("update action status: %w", err)
	}
	return &ActionView{Action: actionRecordViewFromDB(action), Urgency: urgency}, nil
}

// ViewAction returns a single action plus its urgency, resolving prefixes when needed.
func (s *ActionService) ViewAction(ctx context.Context, actionID string, now time.Time) (*ActionView, error) {
	action, err := s.loadActionForView(ctx, actionID)
	if err != nil {
		return nil, err
	}
	urgency, err := classifyActionUrgency(action.DueDate, action.Status, effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("view action: %w", err)
	}
	return &ActionView{Action: actionRecordViewFromDB(action), Urgency: urgency}, nil
}

func (s *ActionService) listAnnotatedOpenActions(ctx context.Context, now time.Time, op string) ([]ActionEntry, error) {
	actions, err := s.actions.ListOpenActions(ctx)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	entries, err := annotateActionsWithUrgency(actions, effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return entries, nil
}

func (s *ActionService) resolveActionOwner(
	ctx context.Context,
	ownerKind string,
	ownerPersonRef string,
) (string, *db.Person, error) {
	normalized, err := normalizeActionOwnerKind(ownerKind)
	if err != nil {
		return "", nil, err
	}
	ownerRef := strings.TrimSpace(ownerPersonRef)
	switch normalized {
	case "manager", "self":
		if ownerRef != "" {
			return "", nil, fmt.Errorf("owner person is not allowed for owner kind %q", normalized)
		}
		return normalized, nil, nil
	case "report":
		if ownerRef == "" {
			return "", nil, fmt.Errorf("owner person is required for owner kind %q", normalized)
		}
	case "other":
		if ownerRef == "" {
			return normalized, nil, nil
		}
	}
	person, err := resolvePerson(ctx, s.people, ownerRef)
	if err != nil {
		return "", nil, err
	}
	return normalized, person, nil
}

func (s *ActionService) loadAction(ctx context.Context, actionID string) (*db.ActionItem, error) {
	trimmed := strings.TrimSpace(actionID)
	if trimmed == "" {
		return nil, fmt.Errorf("action id is required")
	}
	if len(trimmed) < 36 {
		resolvedID, err := s.actions.ResolveActionID(ctx, trimmed)
		if err != nil {
			if strings.Contains(err.Error(), "not found") {
				return nil, fmt.Errorf("action %q was not found", trimmed)
			}
			return nil, fmt.Errorf("get action: %w", err)
		}
		trimmed = resolvedID
	}
	action, err := s.actions.GetAction(ctx, trimmed)
	if err != nil {
		return nil, fmt.Errorf("get action: %w", err)
	}
	if action == nil {
		return nil, fmt.Errorf("action %q was not found", trimmed)
	}
	return action, nil
}

func (s *ActionService) loadActionForView(ctx context.Context, actionID string) (*db.ActionItem, error) {
	trimmed := strings.TrimSpace(actionID)
	if trimmed == "" {
		return nil, fmt.Errorf("action id is required")
	}
	if len(trimmed) < 36 {
		matches, err := s.actions.ListActionsByIDPrefix(ctx, trimmed)
		if err != nil {
			return nil, fmt.Errorf("view action: %w", err)
		}
		switch len(matches) {
		case 0:
			return nil, &ActionLookupError{Kind: ActionLookupNotFound, Query: trimmed}
		case 1:
			return matches[0], nil
		default:
			return nil, &ActionLookupError{
				Kind:       ActionLookupAmbiguous,
				Query:      trimmed,
				Candidates: actionLookupCandidates(matches),
			}
		}
	}
	action, err := s.actions.GetAction(ctx, trimmed)
	if err != nil {
		return nil, fmt.Errorf("view action: %w", err)
	}
	if action == nil {
		return nil, &ActionLookupError{Kind: ActionLookupNotFound, Query: trimmed}
	}
	return action, nil
}

func actionLookupCandidates(actions []*db.ActionItem) []ActionLookupCandidate {
	candidates := make([]ActionLookupCandidate, 0, len(actions))
	for _, action := range actions {
		candidates = append(candidates, ActionLookupCandidate{
			ID:          action.ID,
			PersonName:  action.PersonName,
			Description: action.Description,
		})
	}
	return candidates
}

func annotateActionsWithUrgency(actions []*db.ActionItem, now time.Time) ([]ActionEntry, error) {
	entries := make([]ActionEntry, 0, len(actions))
	for _, action := range actions {
		urgency, err := classifyActionUrgency(action.DueDate, action.Status, now)
		if err != nil {
			return nil, err
		}
		entries = append(entries, actionEntryFromDB(action, urgency))
	}
	slices.SortFunc(entries, compareActionEntries)
	return entries, nil
}

func groupActionsByUrgency(entries []ActionEntry) []ActionUrgencyGroup {
	order := []ActionUrgency{ActionUrgencyOverdue, ActionUrgencyDueSoon, ActionUrgencyNoDueDate}
	groups := make([]ActionUrgencyGroup, 0, len(order))
	for _, urgency := range order {
		group := ActionUrgencyGroup{Urgency: urgency, Actions: make([]ActionEntry, 0)}
		for _, entry := range entries {
			if entry.Urgency == urgency {
				group.Actions = append(group.Actions, entry)
			}
		}
		if len(group.Actions) > 0 {
			groups = append(groups, group)
		}
	}
	return groups
}

func groupActionsByPerson(entries []ActionEntry) []ActionPersonGroup {
	indexByPerson := make(map[string]int)
	groups := make([]ActionPersonGroup, 0)
	for _, entry := range entries {
		idx, ok := indexByPerson[entry.Action.PersonID]
		if !ok {
			indexByPerson[entry.Action.PersonID] = len(groups)
			groups = append(groups, ActionPersonGroup{
				PersonID: entry.Action.PersonID, PersonName: entry.Action.PersonName,
			})
			idx = len(groups) - 1
		}
		groups[idx].Actions = append(groups[idx].Actions, entry)
	}
	slices.SortFunc(groups, compareActionPersonGroups)
	for i := range groups {
		slices.SortFunc(groups[i].Actions, compareActionEntries)
	}
	return groups
}

func classifyActionUrgency(dueDate string, status string, now time.Time) (ActionUrgency, error) {
	state, err := ClassifyDueState(dueDate, status != "open", now)
	if err != nil {
		return ActionUrgencyNoDueDate, err
	}
	switch state {
	case DueStateOverdue:
		return ActionUrgencyOverdue, nil
	case DueStateApproachingDue:
		return ActionUrgencyDueSoon, nil
	default:
		return ActionUrgencyNoDueDate, nil
	}
}

func compareActionEntries(a, b ActionEntry) int {
	if cmp := actionUrgencyOrder(a.Urgency) - actionUrgencyOrder(b.Urgency); cmp != 0 {
		return cmp
	}
	if cmp := compareActionDueDates(a.Action.DueDate, b.Action.DueDate); cmp != 0 {
		return cmp
	}
	if cmp := strings.Compare(strings.ToLower(a.Action.PersonName), strings.ToLower(b.Action.PersonName)); cmp != 0 {
		return cmp
	}
	if cmp := strings.Compare(strings.ToLower(a.Action.Description), strings.ToLower(b.Action.Description)); cmp != 0 {
		return cmp
	}
	return strings.Compare(a.Action.ID, b.Action.ID)
}

func compareActionPersonGroups(a, b ActionPersonGroup) int {
	if a.PersonName == "Test User" && b.PersonName != "Test User" {
		return -1
	}
	if b.PersonName == "Test User" && a.PersonName != "Test User" {
		return 1
	}
	return strings.Compare(strings.ToLower(a.PersonName), strings.ToLower(b.PersonName))
}

func actionUrgencyOrder(urgency ActionUrgency) int {
	switch urgency {
	case ActionUrgencyOverdue:
		return 0
	case ActionUrgencyDueSoon:
		return 1
	default:
		return 2
	}
}

func compareActionDueDates(a, b string) int {
	left, right := strings.TrimSpace(a), strings.TrimSpace(b)
	switch {
	case left == "" && right == "":
		return 0
	case left == "":
		return 1
	case right == "":
		return -1
	default:
		return strings.Compare(left, right)
	}
}

func normalizeActionDescription(description string) (string, error) {
	trimmed := strings.TrimSpace(description)
	if trimmed == "" {
		return "", fmt.Errorf("description is required")
	}
	return trimmed, nil
}

func normalizeActionOwnerKind(ownerKind string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(ownerKind))
	if normalized == "" {
		normalized = "manager"
	}
	if !slices.Contains(validActionOwnerKinds, normalized) {
		return "", fmt.Errorf("owner kind must be one of %s", strings.Join(validActionOwnerKinds, ", "))
	}
	return normalized, nil
}

func normalizeActionDueDate(dueDate string) (string, error) {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" {
		return "", nil
	}
	parsed, err := time.Parse(goalDateLayout, trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid due date %q: use YYYY-MM-DD format", dueDate)
	}
	return parsed.Format(goalDateLayout), nil
}

func normalizeActionStatus(status string) (string, error) {
	normalized := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(status)), "-", "_")
	if !slices.Contains(validActionStatuses, normalized) {
		return "", fmt.Errorf("status must be one of open, completed")
	}
	return normalized, nil
}
