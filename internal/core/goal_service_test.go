package core

import (
	"context"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClassifyDueState(t *testing.T) {
	now := time.Date(2026, 3, 29, 9, 0, 0, 0, time.UTC)

	tests := []struct {
		name       string
		dueDate    string
		isTerminal bool
		want       DueState
		wantErr    string
	}{
		{
			name:    "no due date",
			dueDate: "",
			want:    DueStateNone,
		},
		{
			name:    "overdue",
			dueDate: "2026-03-28",
			want:    DueStateOverdue,
		},
		{
			name:    "due today is approaching",
			dueDate: "2026-03-29",
			want:    DueStateApproachingDue,
		},
		{
			name:    "within 14 days is approaching",
			dueDate: "2026-04-12",
			want:    DueStateApproachingDue,
		},
		{
			name:    "beyond 14 days has no marker",
			dueDate: "2026-04-13",
			want:    DueStateNone,
		},
		{
			name:       "terminal items are not flagged",
			dueDate:    "2026-03-20",
			isTerminal: true,
			want:       DueStateNone,
		},
		{
			name:    "invalid due date",
			dueDate: "03-29-2026",
			wantErr: "due date",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ClassifyDueState(tc.dueDate, tc.isTerminal, now)
			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestClassifyDueState_UsesNowLocationForDateOnlyDueDates(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	require.NoError(t, err)

	now := time.Date(2026, 1, 9, 23, 10, 0, 0, newYork)
	tests := []struct {
		name    string
		dueDate string
		want    DueState
	}{
		{
			name:    "today in local time is approaching",
			dueDate: "2026-01-09",
			want:    DueStateApproachingDue,
		},
		{
			name:    "yesterday in local time is overdue",
			dueDate: "2026-01-08",
			want:    DueStateOverdue,
		},
		{
			name:    "beyond local 14-day window has no marker",
			dueDate: "2026-01-24",
			want:    DueStateNone,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ClassifyDueState(tc.dueDate, false, now)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestGoalService_CreateGoal_DefaultsToOpenAndRecordsCreatedAt(t *testing.T) {
	svc, deps := newGoalService()

	result, err := svc.CreateGoal(context.Background(), CreateGoalInput{
		PersonRef:   "alex",
		Title:       "Own Q3 roadmap",
		Description: "Draft the roadmap and socialize it",
		DueDate:     "2026-04-10",
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Alex Chen", result.Person.Name)
	assert.Equal(t, "Own Q3 roadmap", result.Goal.Title)
	assert.Equal(t, "Draft the roadmap and socialize it", result.Goal.Description)
	assert.Equal(t, "open", result.Goal.Status)
	assert.Equal(t, "2026-04-10", result.Goal.DueDate)
	assert.Nil(t, result.Goal.CompletedAt)
	assert.Equal(t, fixedGoalNow(), result.Goal.CreatedAt)
	assert.Equal(t, fixedGoalNow(), result.Goal.UpdatedAt)
	require.Len(t, deps.goals, 1)
	assert.Equal(t, result.Goal.ID, deps.goals[0].ID)
}

func TestGoalService_CreateGoal_ResolvesSelf(t *testing.T) {
	svc, _ := newGoalService()

	result, err := svc.CreateGoal(context.Background(), CreateGoalInput{
		PersonRef: "self",
		Title:     "Complete certification",
	})
	require.NoError(t, err)
	assert.Equal(t, "self-1", result.Goal.PersonID)
}

func TestGoalService_CreateGoal_RejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateGoalInput
		wantErr string
	}{
		{
			name: "missing title",
			input: CreateGoalInput{
				PersonRef: "alex",
			},
			wantErr: "title",
		},
		{
			name: "invalid due date",
			input: CreateGoalInput{
				PersonRef: "alex",
				Title:     "Own Q3 roadmap",
				DueDate:   "2026/04/10",
			},
			wantErr: "due date",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := newGoalService()

			_, err := svc.CreateGoal(context.Background(), tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestGoalService_ListGoals_IncludesDueState(t *testing.T) {
	svc, deps := newGoalService()
	now := fixedGoalNow()
	deps.goals = []*db.Goal{
		{
			ID:         "goal-1",
			PersonID:   "person-1",
			Title:      "Roadmap",
			Status:     "open",
			DueDate:    "2026-04-05",
			CreatedAt:  now,
			UpdatedAt:  now,
			PersonName: "Alex Chen",
		},
		{
			ID:         "goal-2",
			PersonID:   "person-1",
			Title:      "Review packet",
			Status:     "in_progress",
			DueDate:    "2026-03-20",
			CreatedAt:  now,
			UpdatedAt:  now,
			PersonName: "Alex Chen",
		},
		{
			ID:         "goal-3",
			PersonID:   "person-1",
			Title:      "Finished item",
			Status:     "completed",
			DueDate:    "2026-04-02",
			CreatedAt:  now,
			UpdatedAt:  now,
			PersonName: "Alex Chen",
		},
	}

	view, err := svc.ListGoals(context.Background(), "alex", now)
	require.NoError(t, err)
	require.Len(t, view.Goals, 3)
	assert.Equal(t, "Alex Chen", view.Person.Name)
	assert.Equal(t, DueStateOverdue, view.Goals[0].DueState)
	assert.Equal(t, DueStateApproachingDue, view.Goals[1].DueState)
	assert.Equal(t, DueStateNone, view.Goals[2].DueState)
}

func TestGoalService_ViewGoal_ReturnsGoalAndDueState(t *testing.T) {
	svc, deps := newGoalService()
	now := fixedGoalNow()
	deps.goals = []*db.Goal{
		{
			ID:         "goal-1",
			PersonID:   "person-1",
			Title:      "Roadmap",
			Status:     "open",
			DueDate:    "2026-04-05",
			CreatedAt:  now,
			UpdatedAt:  now,
			PersonName: "Alex Chen",
		},
	}

	view, err := svc.ViewGoal(context.Background(), "goal-1", now)
	require.NoError(t, err)
	assert.Equal(t, "Alex Chen", view.Goal.PersonName)
	assert.Equal(t, DueStateApproachingDue, view.DueState)
}

func TestGoalService_ViewGoal_ResolvesShortID(t *testing.T) {
	svc, deps := newGoalService()
	now := fixedGoalNow()
	deps.goals = []*db.Goal{
		{
			ID:         "550e8400-e29b-41d4-a716-446655440000",
			PersonID:   "person-1",
			Title:      "Roadmap",
			Status:     "open",
			DueDate:    "2026-04-05",
			CreatedAt:  now,
			UpdatedAt:  now,
			PersonName: "Alex Chen",
		},
	}

	view, err := svc.ViewGoal(context.Background(), "550e8400", now)
	require.NoError(t, err)
	assert.Equal(t, "550e8400-e29b-41d4-a716-446655440000", view.Goal.ID)
	assert.Equal(t, "550e8400", deps.lastResolvedGoalPrefix)
}

func TestGoalService_UpdateGoalStatus(t *testing.T) {
	now := fixedGoalNow()

	tests := []struct {
		name       string
		status     string
		wantStatus string
		wantSet    bool
		wantErr    string
	}{
		{
			name:       "in progress keeps completed_at empty",
			status:     "in-progress",
			wantStatus: "in_progress",
		},
		{
			name:       "completed sets completed_at",
			status:     "completed",
			wantStatus: "completed",
			wantSet:    true,
		},
		{
			name:       "abandoned sets completed_at",
			status:     "abandoned",
			wantStatus: "abandoned",
			wantSet:    true,
		},
		{
			name:    "invalid status",
			status:  "done",
			wantErr: "status",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, deps := newGoalService()
			deps.goals = []*db.Goal{
				{
					ID:         "goal-1",
					PersonID:   "person-1",
					Title:      "Roadmap",
					Status:     "open",
					CreatedAt:  now.Add(-24 * time.Hour),
					UpdatedAt:  now.Add(-24 * time.Hour),
					PersonName: "Alex Chen",
				},
			}

			view, err := svc.UpdateGoalStatus(context.Background(), "goal-1", tc.status, now)
			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.wantStatus, view.Goal.Status)
			assert.Equal(t, now, view.Goal.UpdatedAt)
			if tc.wantSet {
				require.NotNil(t, view.Goal.CompletedAt)
				assert.Equal(t, now, view.Goal.CompletedAt.UTC())
			} else {
				assert.Nil(t, view.Goal.CompletedAt)
			}
		})
	}
}

func TestGoalService_UpdateGoalStatus_ResolvesShortID(t *testing.T) {
	svc, deps := newGoalService()
	now := fixedGoalNow()
	deps.goals = []*db.Goal{
		{
			ID:         "550e8400-e29b-41d4-a716-446655440000",
			PersonID:   "person-1",
			Title:      "Roadmap",
			Status:     "open",
			CreatedAt:  now.Add(-24 * time.Hour),
			UpdatedAt:  now.Add(-24 * time.Hour),
			PersonName: "Alex Chen",
		},
	}

	view, err := svc.UpdateGoalStatus(context.Background(), "550e8400", "completed", now)
	require.NoError(t, err)
	assert.Equal(t, "completed", view.Goal.Status)
	assert.Equal(t, "550e8400", deps.lastResolvedGoalPrefix)
}

type goalServiceDeps struct {
	persons                []*db.Person
	goals                  []*db.Goal
	lastResolvedGoalPrefix string
}

func newGoalService() (*GoalService, *goalServiceDeps) {
	deps := &goalServiceDeps{
		persons: []*db.Person{
			{ID: "self-1", Name: "Test User", Relationship: "self", Status: "active"},
			{ID: "person-1", Name: "Alex Chen", Relationship: "report", Status: "active"},
		},
	}
	return newGoalServiceWithClock(deps, deps, fixedGoalNow), deps
}

func (d *goalServiceDeps) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	for _, person := range d.persons {
		if person.Relationship == relationship {
			return person, nil
		}
	}
	return nil, nil
}

func (d *goalServiceDeps) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
	var persons []*db.Person
	for _, person := range d.persons {
		if person.Relationship == "self" {
			continue
		}
		if includeInactive || person.Status == "active" {
			persons = append(persons, person)
		}
	}
	return persons, nil
}

func (d *goalServiceDeps) InsertGoal(_ context.Context, goal *db.Goal) error {
	cloned := *goal
	d.goals = append(d.goals, &cloned)
	return nil
}

func (d *goalServiceDeps) ListGoalsByPerson(_ context.Context, personID string) ([]*db.Goal, error) {
	var goals []*db.Goal
	for _, goal := range d.goals {
		if goal.PersonID != personID {
			continue
		}
		cloned := *goal
		goals = append(goals, &cloned)
	}
	return goals, nil
}

func (d *goalServiceDeps) GetGoal(_ context.Context, goalID string) (*db.Goal, error) {
	for _, goal := range d.goals {
		if goal.ID == goalID {
			cloned := *goal
			return &cloned, nil
		}
	}
	return nil, nil
}

func (d *goalServiceDeps) ResolveGoalID(_ context.Context, prefix string) (string, error) {
	d.lastResolvedGoalPrefix = prefix
	for _, goal := range d.goals {
		if len(goal.ID) >= len(prefix) && goal.ID[:len(prefix)] == prefix {
			return goal.ID, nil
		}
	}
	return "", assert.AnError
}

func (d *goalServiceDeps) UpdateGoal(_ context.Context, updated *db.Goal) error {
	for i, goal := range d.goals {
		if goal.ID == updated.ID {
			cloned := *updated
			d.goals[i] = &cloned
			return nil
		}
	}
	return assert.AnError
}

func fixedGoalNow() time.Time {
	return time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
}
