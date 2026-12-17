package db_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/testutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateRepo_ListInsertUpdateReplaceAssignAndDelete(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewTemplateRepository(conn)
	personRepo := db.NewPersonRepository(conn)
	ctx := context.Background()
	now := time.Date(2026, 4, 3, 12, 0, 0, 0, time.UTC)

	seedTemplatePeople(t, ctx, personRepo, now)

	templates, err := repo.ListTemplates(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, templates)

	defaultTemplate := findTemplateByName(t, templates, "default")
	assert.True(t, defaultTemplate.IsBuiltin)
	assert.Equal(t, 5, defaultTemplate.SectionCount)

	gotSections, err := repo.ListTemplateSections(ctx, defaultTemplate.ID)
	require.NoError(t, err)
	require.Len(t, gotSections, 5)

	custom := &db.MeetingTemplate{
		ID:          uuid.NewString(),
		Name:        "custom",
		Description: "Custom template for project syncs",
		IsBuiltin:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	require.NoError(t, repo.InsertTemplate(ctx, custom))

	require.NoError(t, repo.ReplaceTemplateSections(ctx, custom.ID, []*db.MeetingTemplateSection{
		{
			ID:         uuid.NewString(),
			TemplateID: custom.ID,
			Name:       "Wins",
			SortOrder:  1,
		},
		{
			ID:         uuid.NewString(),
			TemplateID: custom.ID,
			Name:       "Risks",
			SortOrder:  2,
		},
	}))

	custom.Description = "Updated description"
	custom.UpdatedAt = now.Add(time.Minute)
	require.NoError(t, repo.UpdateTemplate(ctx, custom))

	templates, err = repo.ListTemplates(ctx)
	require.NoError(t, err)
	custom = findTemplateByName(t, templates, "custom")
	assert.Equal(t, 2, custom.SectionCount)
	assert.Equal(t, "Updated description", custom.Description)

	gotSections, err = repo.ListTemplateSections(ctx, custom.ID)
	require.NoError(t, err)
	require.Len(t, gotSections, 2)
	assert.Equal(t, "Wins", gotSections[0].Name)

	require.NoError(t, repo.AssignTemplateToPerson(ctx, "person-1", custom.ID))

	assigned, err := repo.GetAssignedTemplateForPerson(ctx, "person-1")
	require.NoError(t, err)
	require.NotNil(t, assigned)
	assert.Equal(t, custom.ID, assigned.ID)

	persons, err := repo.ListAssignedPersons(ctx, custom.ID)
	require.NoError(t, err)
	require.Len(t, persons, 1)
	assert.Equal(t, "Alex Chen", persons[0].Name)

	count, err := repo.CountTemplates(ctx)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, count, 6)

	require.NoError(t, repo.AssignTemplateToPerson(ctx, "person-1", defaultTemplate.ID))
	require.NoError(t, repo.DeleteTemplate(ctx, custom.ID))

	assigned, err = repo.GetAssignedTemplateForPerson(ctx, "person-1")
	require.NoError(t, err)
	require.NotNil(t, assigned)
	assert.Equal(t, defaultTemplate.ID, assigned.ID)
}

func TestTemplateRepo_GetTemplateByName_LoadsSections(t *testing.T) {
	conn := testutil.NewTestDB(t)
	repo := db.NewTemplateRepository(conn)
	ctx := context.Background()

	tmpl, err := repo.GetTemplateByName(ctx, "career")
	require.NoError(t, err)
	require.NotNil(t, tmpl)
	assert.Equal(t, "career", tmpl.Name)
	require.Len(t, tmpl.Sections, 7)
	assert.Equal(t, "Goal — What do you want to achieve?", tmpl.Sections[1].Name)
	assert.Contains(t, tmpl.Sections[1].Description, "What do you want to achieve?")
	assert.Equal(t, "Will — What will you commit to?", tmpl.Sections[4].Name)

	missing, err := repo.GetTemplateByName(ctx, "missing")
	require.NoError(t, err)
	assert.Nil(t, missing)
}

func seedTemplatePeople(
	t *testing.T,
	ctx context.Context,
	repo db.PersonRepository,
	now time.Time,
) {
	t.Helper()

	for _, person := range []db.Person{
		{
			ID:           "self-1",
			Name:         "Test User",
			Relationship: "self",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
		{
			ID:           "person-1",
			Name:         "Alex Chen",
			Relationship: "report",
			Status:       "active",
			CreatedAt:    now,
			UpdatedAt:    now,
		},
	} {
		person := person
		require.NoError(t, repo.InsertPerson(ctx, &person))
	}
}

func findTemplateByName(t *testing.T, templates []*db.MeetingTemplate, name string) *db.MeetingTemplate {
	t.Helper()
	for _, tmpl := range templates {
		if tmpl.Name == name {
			return tmpl
		}
	}
	t.Fatalf("template %q not found", name)
	return nil
}
