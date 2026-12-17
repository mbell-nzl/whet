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

func TestAgendaService_AddAgendaItem_ValidatesAndCreatesOpenItem(t *testing.T) {
	tests := []struct {
		name    string
		input   AddAgendaItemInput
		wantErr string
	}{
		{
			name: "missing person",
			input: AddAgendaItemInput{
				Content: "Ask about roadmap",
			},
			wantErr: "person reference",
		},
		{
			name: "missing content",
			input: AddAgendaItemInput{
				PersonRef: "self",
			},
			wantErr: "content",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc, _ := newAgendaService()
			_, err := svc.AddAgendaItem(context.Background(), tc.input)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.wantErr)
		})
	}

	svc, repo := newAgendaService()
	result, err := svc.AddAgendaItem(context.Background(), AddAgendaItemInput{
		PersonRef: "Alex Chen",
		Content:   " Ask about roadmap priorities ",
	})
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "Alex Chen", result.Person.Name)
	assert.Equal(t, "Ask about roadmap priorities", result.Item.Content)
	assert.Equal(t, "open", result.Item.Status)
	assert.Equal(t, fixedAgendaNow(), result.Item.CreatedAt)
	assert.Equal(t, fixedAgendaNow(), result.Item.UpdatedAt)
	require.Len(t, repo.items, 1)
}

func TestAgendaService_ListOpenAndDeferred_ResolvesPersonAndOrdersOldestFirst(t *testing.T) {
	svc, repo := newAgendaService()
	now := fixedAgendaNow()
	repo.items = []*db.AgendaItem{
		newAgendaFixture("item-3", "person-1", "Alex Chen", "Raised already", "raised", now.Add(2*time.Minute)),
		newAgendaFixture("item-2", "person-1", "Alex Chen", "Deferred topic", "deferred", now.Add(time.Minute)),
		newAgendaFixture("item-1", "person-1", "Alex Chen", "Open topic", "open", now),
	}

	view, err := svc.ListAgendaItems(context.Background(), "Alex Chen")
	require.NoError(t, err)
	assert.Equal(t, "Alex Chen", view.Person.Name)
	require.Len(t, view.Items, 2)
	assert.Equal(t, "item-1", view.Items[0].ID)
	assert.Equal(t, "item-2", view.Items[1].ID)

	items, err := svc.ListOpenAndDeferred(context.Background(), "person-1")
	require.NoError(t, err)
	require.Len(t, items, 2)
	assert.Equal(t, "item-1", items[0].ID)
	assert.Equal(t, "item-2", items[1].ID)
}

func TestAgendaService_UpdateAgendaStatus_ResolvesShortIDAndValidatesTransitions(t *testing.T) {
	svc, repo := newAgendaService()
	now := fixedAgendaNow()
	repo.items = []*db.AgendaItem{
		newAgendaFixture("550e8400-e29b-41d4-a716-446655440000", "person-1", "Alex Chen", "Open topic", "open", now),
		newAgendaFixture(
			"11111111-e29b-41d4-a716-446655440000",
			"person-1",
			"Alex Chen",
			"Deferred topic",
			"deferred",
			now.Add(time.Minute),
		),
		newAgendaFixture(
			"22222222-e29b-41d4-a716-446655440000",
			"person-1",
			"Alex Chen",
			"Raised topic",
			"raised",
			now.Add(2*time.Minute),
		),
	}

	item, err := svc.UpdateAgendaStatus(context.Background(), "550e8400", "deferred")
	require.NoError(t, err)
	assert.Equal(t, "deferred", item.Status)
	assert.Equal(t, "550e8400", repo.lastResolvedPrefix)

	item, err = svc.UpdateAgendaStatus(context.Background(), "11111111", "open")
	require.NoError(t, err)
	assert.Equal(t, "open", item.Status)

	_, err = svc.UpdateAgendaStatus(context.Background(), "22222222", "deferred")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot change topic status")

	_, err = svc.UpdateAgendaStatus(context.Background(), "missing", "raised")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "was not found")
}

func fixedAgendaNow() time.Time {
	return time.Date(2026, 4, 3, 10, 0, 0, 0, time.UTC)
}

func newAgendaFixture(
	id string,
	personID string,
	personName string,
	content string,
	status string,
	createdAt time.Time,
) *db.AgendaItem {
	return &db.AgendaItem{
		ID:         id,
		PersonID:   personID,
		PersonName: personName,
		Content:    content,
		Status:     status,
		CreatedAt:  createdAt,
		UpdatedAt:  createdAt,
	}
}

func newAgendaService() (*AgendaService, *stubAgendaRepo) {
	repo := &stubAgendaRepo{
		persons: []*db.Person{
			{
				ID:           "self-1",
				Name:         "Test User",
				Relationship: "self",
				Status:       "active",
				CreatedAt:    fixedAgendaNow(),
				UpdatedAt:    fixedAgendaNow(),
			},
			{
				ID:           "person-1",
				Name:         "Alex Chen",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    fixedAgendaNow(),
				UpdatedAt:    fixedAgendaNow(),
			},
			{
				ID:           "person-2",
				Name:         "Alex Carter",
				Relationship: "report",
				Status:       "active",
				CreatedAt:    fixedAgendaNow(),
				UpdatedAt:    fixedAgendaNow(),
			},
		},
	}
	return newAgendaServiceWithClock(repo, repo, func() time.Time { return fixedAgendaNow() }), repo
}

type stubAgendaRepo struct {
	persons             []*db.Person
	items               []*db.AgendaItem
	lastResolvedPrefix  string
	lastUpdatedAgendaID string
}

func (r *stubAgendaRepo) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	for _, person := range r.persons {
		if person.Relationship == relationship {
			return person, nil
		}
	}
	return nil, nil
}

func (r *stubAgendaRepo) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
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

func (r *stubAgendaRepo) InsertAgendaItem(_ context.Context, item *db.AgendaItem) error {
	copy := *item
	r.items = append(r.items, &copy)
	return nil
}

func (r *stubAgendaRepo) ListOpenAndDeferredAgendaItems(_ context.Context, personID string) ([]*db.AgendaItem, error) {
	var out []*db.AgendaItem
	for _, item := range r.items {
		if item.PersonID != personID {
			continue
		}
		if item.Status == "raised" {
			continue
		}
		copy := *item
		out = append(out, &copy)
	}
	return out, nil
}

func (r *stubAgendaRepo) GetAgendaItem(_ context.Context, itemID string) (*db.AgendaItem, error) {
	for _, item := range r.items {
		if item.ID == itemID {
			copy := *item
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *stubAgendaRepo) ResolveAgendaItemID(_ context.Context, prefix string) (string, error) {
	r.lastResolvedPrefix = prefix
	for _, item := range r.items {
		if len(item.ID) >= len(prefix) && item.ID[:len(prefix)] == prefix {
			return item.ID, nil
		}
	}
	return "", fmt.Errorf("topic id prefix %q not found", prefix)
}

func (r *stubAgendaRepo) UpdateAgendaItem(_ context.Context, item *db.AgendaItem) error {
	copy := *item
	r.lastUpdatedAgendaID = item.ID
	for i, existing := range r.items {
		if existing.ID == item.ID {
			r.items[i] = &copy
			return nil
		}
	}
	r.items = append(r.items, &copy)
	return nil
}
