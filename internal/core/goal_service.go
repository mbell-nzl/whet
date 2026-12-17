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

const goalDateLayout = "2006-01-02"

var validGoalStatuses = []string{"open", "in_progress", "completed", "abandoned"}

// DueState classifies date-based urgency for active work items.
type DueState string

const (
	DueStateNone           DueState = ""
	DueStateApproachingDue DueState = "approaching_due"
	DueStateOverdue        DueState = "overdue"
)

// CreateGoalInput contains the user-supplied goal creation fields.
type CreateGoalInput struct {
	PersonRef   string
	Title       string
	Description string
	DueDate     string
}

// GoalCreateResult returns the created goal plus its resolved person.
type GoalCreateResult struct {
	Person *db.Person
	Goal   *db.Goal
}

type goalRepository interface {
	InsertGoal(ctx context.Context, goal *db.Goal) error
	ListGoalsByPerson(ctx context.Context, personID string) ([]*db.Goal, error)
	GetGoal(ctx context.Context, goalID string) (*db.Goal, error)
	ResolveGoalID(ctx context.Context, prefix string) (string, error)
	UpdateGoal(ctx context.Context, goal *db.Goal) error
}

// GoalService validates and shapes goal workflows.
type GoalService struct {
	people personResolverRepo
	goals  goalRepository
	now    func() time.Time
}

// NewGoalService creates a GoalService backed by repository interfaces.
func NewGoalService(people personResolverRepo, goals goalRepository) *GoalService {
	return newGoalServiceWithClock(people, goals, time.Now)
}

func newGoalServiceWithClock(
	people personResolverRepo,
	goals goalRepository,
	now func() time.Time,
) *GoalService {
	return &GoalService{
		people: people,
		goals:  goals,
		now:    now,
	}
}

// CreateGoal resolves a person reference, validates fields, and stores a goal.
func (s *GoalService) CreateGoal(ctx context.Context, input CreateGoalInput) (*GoalCreateResult, error) {
	person, err := resolvePerson(ctx, s.people, input.PersonRef)
	if err != nil {
		return nil, err
	}
	title, err := normalizeGoalTitle(input.Title)
	if err != nil {
		return nil, err
	}
	dueDate, err := normalizeGoalDueDate(input.DueDate)
	if err != nil {
		return nil, err
	}

	now := s.now().UTC()
	goal := &db.Goal{
		ID:          uuid.New().String(),
		PersonID:    person.ID,
		PersonName:  person.Name,
		Title:       title,
		Description: strings.TrimSpace(input.Description),
		Status:      "open",
		DueDate:     dueDate,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.goals.InsertGoal(ctx, goal); err != nil {
		return nil, fmt.Errorf("create goal: %w", err)
	}
	return &GoalCreateResult{Person: person, Goal: goal}, nil
}

// ListGoals resolves a person reference and returns their goals with due state.
func (s *GoalService) ListGoals(ctx context.Context, ref string, now time.Time) (*GoalListView, error) {
	person, err := resolvePerson(ctx, s.people, ref)
	if err != nil {
		return nil, err
	}
	goals, err := s.goals.ListGoalsByPerson(ctx, person.ID)
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}
	entries, err := annotateGoalsWithDueState(goals, effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("list goals: %w", err)
	}
	return &GoalListView{Person: personRecordViewFromDB(person), Goals: entries}, nil
}

// ListGoalsForPerson returns a person's goals with due state by id.
func (s *GoalService) ListGoalsForPerson(ctx context.Context, personID string, now time.Time) ([]GoalEntry, error) {
	trimmedID := strings.TrimSpace(personID)
	if trimmedID == "" {
		return nil, fmt.Errorf("person id is required")
	}
	goals, err := s.goals.ListGoalsByPerson(ctx, trimmedID)
	if err != nil {
		return nil, fmt.Errorf("list goals for person: %w", err)
	}
	entries, err := annotateGoalsWithDueState(goals, effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("list goals for person: %w", err)
	}
	return entries, nil
}

// ViewGoal returns a single goal by id.
func (s *GoalService) ViewGoal(ctx context.Context, goalID string, now time.Time) (*GoalView, error) {
	goal, err := s.loadGoal(ctx, goalID)
	if err != nil {
		return nil, err
	}
	dueState, err := ClassifyDueState(goal.DueDate, isTerminalGoalStatus(goal.Status), effectiveNow(now))
	if err != nil {
		return nil, fmt.Errorf("view goal: %w", err)
	}
	return &GoalView{Goal: goalRecordViewFromDB(goal), DueState: dueState}, nil
}

// UpdateGoalStatus updates a goal status and applies completion timestamps.
func (s *GoalService) UpdateGoalStatus(
	ctx context.Context,
	goalID string,
	status string,
	now time.Time,
) (*GoalView, error) {
	goal, err := s.loadGoal(ctx, goalID)
	if err != nil {
		return nil, err
	}
	normalized, err := normalizeGoalStatus(status)
	if err != nil {
		return nil, err
	}

	updateTime := effectiveNow(now)
	goal.Status = normalized
	goal.UpdatedAt = updateTime
	if isTerminalGoalStatus(normalized) {
		completedAt := updateTime
		goal.CompletedAt = &completedAt
	} else {
		goal.CompletedAt = nil
	}

	if err := s.goals.UpdateGoal(ctx, goal); err != nil {
		return nil, fmt.Errorf("update goal status: %w", err)
	}
	dueState, err := ClassifyDueState(goal.DueDate, isTerminalGoalStatus(goal.Status), updateTime)
	if err != nil {
		return nil, fmt.Errorf("update goal status: %w", err)
	}
	return &GoalView{Goal: goalRecordViewFromDB(goal), DueState: dueState}, nil
}

// ClassifyDueState returns the due-state marker for a dated item.
func ClassifyDueState(dueDate string, isTerminal bool, now time.Time) (DueState, error) {
	trimmed := strings.TrimSpace(dueDate)
	if trimmed == "" || isTerminal {
		return DueStateNone, nil
	}
	evaluationTime := effectiveNow(now)
	due, err := time.ParseInLocation(goalDateLayout, trimmed, evaluationTime.Location())
	if err != nil {
		return DueStateNone, fmt.Errorf("invalid due date %q: use YYYY-MM-DD format", dueDate)
	}

	today := startOfDay(evaluationTime)
	dueDay := startOfDay(due)
	if dueDay.Before(today) {
		return DueStateOverdue, nil
	}
	if dueDay.Sub(today) <= 14*24*time.Hour {
		return DueStateApproachingDue, nil
	}
	return DueStateNone, nil
}

func annotateGoalsWithDueState(goals []*db.Goal, now time.Time) ([]GoalEntry, error) {
	entries := make([]GoalEntry, 0, len(goals))
	for _, goal := range goals {
		dueState, err := ClassifyDueState(goal.DueDate, isTerminalGoalStatus(goal.Status), now)
		if err != nil {
			return nil, err
		}
		entries = append(entries, goalEntryFromDB(goal, dueState))
	}
	slices.SortFunc(entries, compareGoalEntries)
	return entries, nil
}

func compareGoalEntries(a, b GoalEntry) int {
	if cmp := goalDueStateOrder(a.DueState) - goalDueStateOrder(b.DueState); cmp != 0 {
		return cmp
	}
	if cmp := goalStatusOrder(a.Goal.Status) - goalStatusOrder(b.Goal.Status); cmp != 0 {
		return cmp
	}
	return compareGoalDueDates(a.Goal.DueDate, b.Goal.DueDate)
}

func goalDueStateOrder(state DueState) int {
	switch state {
	case DueStateOverdue:
		return 0
	case DueStateApproachingDue:
		return 1
	default:
		return 2
	}
}

func goalStatusOrder(status string) int {
	switch status {
	case "open", "in_progress":
		return 0
	case "completed":
		return 1
	case "abandoned":
		return 2
	default:
		return 3
	}
}

func compareGoalDueDates(left, right string) int {
	if left == "" && right == "" {
		return 0
	}
	if left == "" {
		return 1
	}
	if right == "" {
		return -1
	}
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}

func (s *GoalService) loadGoal(ctx context.Context, goalID string) (*db.Goal, error) {
	trimmedID := strings.TrimSpace(goalID)
	if trimmedID == "" {
		return nil, fmt.Errorf("goal id is required")
	}
	if len(trimmedID) < 36 {
		resolvedID, err := s.goals.ResolveGoalID(ctx, trimmedID)
		if err != nil {
			return nil, fmt.Errorf("view goal: %w", err)
		}
		trimmedID = resolvedID
	}
	goal, err := s.goals.GetGoal(ctx, trimmedID)
	if err != nil {
		return nil, fmt.Errorf("view goal: %w", err)
	}
	if goal == nil {
		return nil, fmt.Errorf("goal %q was not found", trimmedID)
	}
	return goal, nil
}

func normalizeGoalTitle(title string) (string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "", fmt.Errorf("title is required")
	}
	return trimmed, nil
}

func normalizeGoalDueDate(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if _, err := time.Parse(goalDateLayout, trimmed); err != nil {
		return "", fmt.Errorf("invalid due date %q: use YYYY-MM-DD format", raw)
	}
	return trimmed, nil
}

func normalizeGoalStatus(status string) (string, error) {
	normalized := strings.ReplaceAll(strings.ToLower(strings.TrimSpace(status)), "-", "_")
	for _, candidate := range validGoalStatuses {
		if normalized == candidate {
			return normalized, nil
		}
	}
	return "", fmt.Errorf("invalid status %q: must be open, in-progress, completed, or abandoned", status)
}

func isTerminalGoalStatus(status string) bool {
	return status == "completed" || status == "abandoned"
}

func effectiveNow(now time.Time) time.Time {
	if now.IsZero() {
		return time.Now()
	}
	return now
}

func startOfDay(value time.Time) time.Time {
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, value.Location())
}
