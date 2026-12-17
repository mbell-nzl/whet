package core

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestActionService_CreateAction_ValidatesOwnerRules(t *testing.T) {
	tests := []struct {
		name    string
		input   CreateActionInput
		wantErr string
	}{
		{
			name: "missing description",
			input: CreateActionInput{
				PersonRef: "alex",
			},
			wantErr: "description",
		},
		{
			name: "invalid owner kind",
			input: CreateActionInput{
				PersonRef:      "alex",
				Description:    "Send rubric",
				OwnerKind:      "unknown",
				OwnerPersonRef: "",
			},
			wantErr: "owner kind",
		},
		{
			name: "report owner requires owner person",
			input: CreateActionInput{
				PersonRef:   "alex",
				Description: "Send rubric",
				OwnerKind:   "report",
			},
			wantErr: "owner person",
		},
		{
			name: "manager owner forbids owner person",
			input: CreateActionInput{
				PersonRef:      "alex",
				Description:    "Send rubric",
				OwnerKind:      "manager",
				OwnerPersonRef: "sam",
			},
			wantErr: "owner person",
		},
		{
			name: "self owner forbids owner person",
			input: CreateActionInput{
				PersonRef:      "alex",
				Description:    "Draft update",
				OwnerKind:      "self",
				OwnerPersonRef: "self",
			},
			wantErr: "owner person",
		},
		{
			name: "invalid due date",
			input: CreateActionInput{
				PersonRef:   "alex",
				Description: "Send rubric",
				OwnerKind:   "manager",
				DueDate:     "03/29/2026",
			},
			wantErr: "due date",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := newActionService()

			_, err := svc.CreateAction(context.Background(), tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func TestActionService_CreateAction_DefaultsAndResolvesOwnerPerson(t *testing.T) {
	svc, deps := newActionService()

	result, err := svc.CreateAction(context.Background(), CreateActionInput{
		PersonRef:      "alex",
		Description:    "Send promotion rubric",
		OwnerKind:      "report",
		OwnerPersonRef: "sam",
		DueDate:        "2026-04-03",
	})
	require.NoError(t, err)
	require.NotNil(t, result)

	assert.Equal(t, "Alex Chen", result.Person.Name)
	assert.Equal(t, "Sam Torres", result.OwnerPerson.Name)
	assert.Equal(t, "open", result.Action.Status)
	assert.Equal(t, "standalone", result.Action.SourceType)
	assert.Equal(t, "2026-04-03", result.Action.DueDate)
	assert.Equal(t, "report", result.Action.OwnerKind)
	assert.Equal(t, "person-2", result.Action.OwnerPersonID)
	assert.Equal(t, fixedActionNow(), result.Action.CreatedAt)
	assert.Equal(t, fixedActionNow(), result.Action.UpdatedAt)
	require.Len(t, deps.actions, 1)
	assert.Equal(t, result.Action.ID, deps.actions[0].ID)
}

func TestActionService_ListOpenActions_GroupsByUrgency(t *testing.T) {
	svc, deps := newActionService()
	now := fixedActionNow()
	deps.actions = []*db.ActionItem{
		newActionFixture("action-1", "person-1", "Alex Chen", "Overdue action", "2026-03-28", now),
		newActionFixture("action-2", "person-2", "Sam Torres", "Due soon action", "2026-04-04", now),
		newActionFixture("action-3", "self-1", "Test User", "No due date action", "", now),
	}

	view, err := svc.ListOpenActions(context.Background(), now)
	require.NoError(t, err)
	require.Len(t, view.Groups, 3)
	assert.Equal(t, ActionUrgencyOverdue, view.Groups[0].Urgency)
	assert.Equal(t, "action-1", view.Groups[0].Actions[0].Action.ID)
	assert.Equal(t, ActionUrgencyDueSoon, view.Groups[1].Urgency)
	assert.Equal(t, "action-2", view.Groups[1].Actions[0].Action.ID)
	assert.Equal(t, ActionUrgencyNoDueDate, view.Groups[2].Urgency)
	assert.Equal(t, "action-3", view.Groups[2].Actions[0].Action.ID)
}

func TestActionService_ListActionsByPerson_ResolvesSelf(t *testing.T) {
	svc, deps := newActionService()
	now := fixedActionNow()
	deps.actions = []*db.ActionItem{
		newActionFixture("action-1", "self-1", "Test User", "Book offsite venue", "", now),
	}

	view, err := svc.ListActionsByPerson(context.Background(), "self", now)
	require.NoError(t, err)
	assert.Equal(t, "Test User", view.Person.Name)
	require.Len(t, view.Actions, 1)
	assert.Equal(t, "action-1", view.Actions[0].Action.ID)
}

func TestActionService_UpdateActionStatus_RecordsCompletionTimestamp(t *testing.T) {
	svc, deps := newActionService()
	now := fixedActionNow()
	deps.actions = []*db.ActionItem{
		newActionFixture("action-1", "person-1", "Alex Chen", "Send rubric", "2026-04-01", now.Add(-24*time.Hour)),
	}

	view, err := svc.UpdateActionStatus(context.Background(), "action-1", "completed", now)
	require.NoError(t, err)
	assert.Equal(t, "completed", view.Action.Status)
	require.NotNil(t, view.Action.CompletedAt)
	assert.Equal(t, now, view.Action.CompletedAt.UTC())
	assert.Equal(t, now, view.Action.UpdatedAt.UTC())
}

func TestActionService_UpdateActionStatus_ResolvesShortID(t *testing.T) {
	svc, deps := newActionService()
	now := fixedActionNow()
	deps.actions = []*db.ActionItem{
		newActionFixture("550e8400-e29b-41d4-a716-446655440000", "person-1", "Alex Chen", "Send rubric", "", now),
	}

	view, err := svc.UpdateActionStatus(context.Background(), "550e8400", "completed", now)
	require.NoError(t, err)
	assert.Equal(t, "completed", view.Action.Status)
	assert.Equal(t, "550e8400", deps.lastResolvedActionPrefix)
}

func TestActionService_ViewAction_ResolvesPrefixesAndReportsLookupErrors(t *testing.T) {
	now := fixedActionNow()

	tests := []struct {
		name           string
		seed           []*db.ActionItem
		actionID       string
		wantID         string
		wantUrgency    ActionUrgency
		wantErrKind    ActionLookupKind
		wantCandidates []ActionLookupCandidate
		wantErr        string
		wantPrefix     string
	}{
		{
			name: "short prefix resolves success",
			seed: []*db.ActionItem{
				newActionFixture("550e8400-e29b-41d4-a716-446655440000", "person-1", "Alex Chen", "Send rubric", "2026-04-04", now),
			},
			actionID:    "550e84",
			wantID:      "550e8400-e29b-41d4-a716-446655440000",
			wantUrgency: ActionUrgencyDueSoon,
			wantPrefix:  "550e84",
		},
		{
			name: "full uuid resolves success",
			seed: []*db.ActionItem{
				newActionFixture("550e8400-e29b-41d4-a716-446655440001", "person-1", "Alex Chen", "Send rubric", "", now),
			},
			actionID:    "550e8400-e29b-41d4-a716-446655440001",
			wantID:      "550e8400-e29b-41d4-a716-446655440001",
			wantUrgency: ActionUrgencyNoDueDate,
		},
		{
			name: "single character unambiguous prefix resolves success",
			seed: []*db.ActionItem{
				newActionFixture("a50e8400-e29b-41d4-a716-446655440002", "person-1", "Alex Chen", "Send rubric", "", now),
			},
			actionID:    "a",
			wantID:      "a50e8400-e29b-41d4-a716-446655440002",
			wantUrgency: ActionUrgencyNoDueDate,
			wantPrefix:  "a",
		},
		{
			name: "not found",
			seed: []*db.ActionItem{
				newActionFixture("550e8400-e29b-41d4-a716-446655440003", "person-1", "Alex Chen", "Send rubric", "", now),
			},
			actionID:    "deadbeef",
			wantErrKind: ActionLookupNotFound,
			wantErr:     "was not found",
		},
		{
			name: "ambiguous prefix",
			seed: []*db.ActionItem{
				newActionFixture("550e8400-e29b-41d4-a716-446655440004", "person-1", "Alex Chen", "Send rubric", "", now),
				newActionFixture("550e8400-e29b-41d4-a716-446655440005", "person-2", "Sam Torres", "Review packet", "", now),
			},
			actionID:    "550e8400",
			wantErrKind: ActionLookupAmbiguous,
			wantCandidates: []ActionLookupCandidate{
				{ID: "550e8400-e29b-41d4-a716-446655440004", PersonName: "Alex Chen", Description: "Send rubric"},
				{ID: "550e8400-e29b-41d4-a716-446655440005", PersonName: "Sam Torres", Description: "Review packet"},
			},
			wantErr:    "is ambiguous",
			wantPrefix: "550e8400",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, deps := newActionService()
			deps.actions = tc.seed

			view, err := svc.ViewAction(context.Background(), tc.actionID, now)
			if tc.wantErr == "" {
				require.NoError(t, err)
				require.NotNil(t, view)
				assert.Equal(t, tc.wantID, view.Action.ID)
				assert.Equal(t, tc.wantUrgency, view.Urgency)
				if tc.wantPrefix != "" {
					assert.Equal(t, tc.wantPrefix, deps.lastLookupPrefix)
				}
				return
			}

			require.Error(t, err)
			assert.Nil(t, view)
			assert.Contains(t, err.Error(), tc.wantErr)
			if tc.wantPrefix != "" {
				assert.Equal(t, tc.wantPrefix, deps.lastLookupPrefix)
			}

			var lookupErr *ActionLookupError
			if tc.wantErrKind != "" {
				require.ErrorAs(t, err, &lookupErr)
				assert.Equal(t, tc.wantErrKind, lookupErr.Kind)
				assert.Equal(t, tc.wantCandidates, lookupErr.Candidates)
			}
		})
	}
}

func TestActionService_ClassifyActionUrgency(t *testing.T) {
	now := fixedActionNow()

	tests := []struct {
		name    string
		dueDate string
		status  string
		want    ActionUrgency
		wantErr string
	}{
		{
			name:    "overdue",
			dueDate: "2026-03-28",
			status:  "open",
			want:    ActionUrgencyOverdue,
		},
		{
			name:    "due soon",
			dueDate: "2026-04-04",
			status:  "open",
			want:    ActionUrgencyDueSoon,
		},
		{
			name:    "later date falls into non-urgent bucket",
			dueDate: "2026-04-20",
			status:  "open",
			want:    ActionUrgencyNoDueDate,
		},
		{
			name:    "completed items are non-urgent",
			dueDate: "2026-03-20",
			status:  "completed",
			want:    ActionUrgencyNoDueDate,
		},
		{
			name:    "no due date",
			dueDate: "",
			status:  "open",
			want:    ActionUrgencyNoDueDate,
		},
		{
			name:    "invalid due date",
			dueDate: "03/29/2026",
			status:  "open",
			wantErr: "due date",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := classifyActionUrgency(tc.dueDate, tc.status, now)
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

func TestActionService_ListOpenActionsByPerson_GroupsByPerson(t *testing.T) {
	svc, deps := newActionService()
	now := fixedActionNow()
	deps.actions = []*db.ActionItem{
		newActionFixture("action-1", "person-1", "Alex Chen", "Due soon action", "2026-04-04", now),
		newActionFixture("action-2", "self-1", "Test User", "Self action", "", now),
		newActionFixture("action-3", "person-1", "Alex Chen", "Overdue action", "2026-03-20", now),
	}

	view, err := svc.ListOpenActionsByPerson(context.Background(), now)
	require.NoError(t, err)
	require.Len(t, view.Groups, 2)
	assert.Equal(t, "Test User", view.Groups[0].PersonName)
	assert.Equal(t, "Alex Chen", view.Groups[1].PersonName)
	require.Len(t, view.Groups[1].Actions, 2)
	assert.Equal(t, "action-3", view.Groups[1].Actions[0].Action.ID)
	assert.Equal(t, ActionUrgencyOverdue, view.Groups[1].Actions[0].Urgency)
	assert.Equal(t, "action-1", view.Groups[1].Actions[1].Action.ID)
}

func TestActionService_UpdateActionStatus_RejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name     string
		actionID string
		status   string
		wantErr  string
	}{
		{
			name:     "missing id",
			actionID: "",
			status:   "completed",
			wantErr:  "action id",
		},
		{
			name:     "missing action",
			actionID: "missing",
			status:   "completed",
			wantErr:  "was not found",
		},
		{
			name:     "invalid status",
			actionID: "action-1",
			status:   "done",
			wantErr:  "status",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, deps := newActionService()
			deps.actions = []*db.ActionItem{
				newActionFixture("action-1", "person-1", "Alex Chen", "Send rubric", "", fixedActionNow()),
			}

			_, err := svc.UpdateActionStatus(context.Background(), tc.actionID, tc.status, fixedActionNow())
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}
}

func fixedActionNow() time.Time {
	return time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)
}

func newActionFixture(
	id string,
	personID string,
	personName string,
	description string,
	dueDate string,
	now time.Time,
) *db.ActionItem {
	return &db.ActionItem{
		ID:          id,
		PersonID:    personID,
		PersonName:  personName,
		Description: description,
		OwnerKind:   "manager",
		Status:      "open",
		DueDate:     dueDate,
		SourceType:  "standalone",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func newActionService() (*ActionService, *stubActionRepo) {
	repo := &stubActionRepo{
		persons: []*db.Person{
			{
				ID:           "self-1",
				Name:         "Test User",
				Relationship: "self",
				Status:       "active",
				CreatedAt:    fixedActionNow(),
				UpdatedAt:    fixedActionNow(),
			},
			{
				ID:           "person-1",
				Name:         "Alex Chen",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    fixedActionNow(),
				UpdatedAt:    fixedActionNow(),
			},
			{
				ID:           "person-2",
				Name:         "Sam Torres",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    fixedActionNow(),
				UpdatedAt:    fixedActionNow(),
			},
		},
	}
	return newActionServiceWithClock(repo, repo, func() time.Time { return fixedActionNow() }), repo
}

type stubActionRepo struct {
	persons                  []*db.Person
	actions                  []*db.ActionItem
	updated                  *db.ActionItem
	lastResolvedActionPrefix string
	lastLookupPrefix         string
}

func (r *stubActionRepo) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	for _, person := range r.persons {
		if person.Relationship == relationship {
			return person, nil
		}
	}
	return nil, nil
}

func (r *stubActionRepo) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
	var out []*db.Person
	for _, person := range r.persons {
		if person.Relationship == "self" {
			continue
		}
		if !includeInactive && person.Status != "active" {
			continue
		}
		out = append(out, person)
	}
	return out, nil
}

func (r *stubActionRepo) InsertAction(_ context.Context, action *db.ActionItem) error {
	copy := *action
	r.actions = append(r.actions, &copy)
	return nil
}

func (r *stubActionRepo) ListOpenActions(_ context.Context) ([]*db.ActionItem, error) {
	return r.filterOpenActions(""), nil
}

func (r *stubActionRepo) ListOpenActionsByPerson(_ context.Context, personID string) ([]*db.ActionItem, error) {
	return r.filterOpenActions(personID), nil
}

func (r *stubActionRepo) GetAction(_ context.Context, actionID string) (*db.ActionItem, error) {
	for _, action := range r.actions {
		if action.ID == actionID {
			copy := *action
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *stubActionRepo) ResolveActionID(_ context.Context, prefix string) (string, error) {
	r.lastResolvedActionPrefix = prefix
	for _, action := range r.actions {
		if len(action.ID) >= len(prefix) && action.ID[:len(prefix)] == prefix {
			copy := *action
			return copy.ID, nil
		}
	}
	return "", fmt.Errorf("action id prefix %q not found", prefix)
}

func (r *stubActionRepo) ListActionsByIDPrefix(_ context.Context, prefix string) ([]*db.ActionItem, error) {
	r.lastLookupPrefix = prefix
	var out []*db.ActionItem
	for _, action := range r.actions {
		if len(action.ID) >= len(prefix) && action.ID[:len(prefix)] == prefix {
			copy := *action
			out = append(out, &copy)
		}
	}
	return out, nil
}

func (r *stubActionRepo) UpdateAction(_ context.Context, action *db.ActionItem) error {
	copy := *action
	r.updated = &copy
	for i, existing := range r.actions {
		if existing.ID == action.ID {
			r.actions[i] = &copy
			return nil
		}
	}
	r.actions = append(r.actions, &copy)
	return nil
}

func (r *stubActionRepo) filterOpenActions(personID string) []*db.ActionItem {
	var out []*db.ActionItem
	for _, action := range r.actions {
		if action.Status != "open" {
			continue
		}
		if personID != "" && action.PersonID != personID {
			continue
		}
		copy := *action
		out = append(out, &copy)
	}
	return out
}
