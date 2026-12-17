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

func TestTemplateService_CreateDuplicateAndResolveTemplate(t *testing.T) {
	svc, repo := newTemplateService()

	created, err := svc.CreateTemplate(context.Background(), CreateTemplateInput{
		Name:        "Manager 1:1",
		Description: "Use this for focused upward meetings",
		Sections: []TemplateSectionInput{
			{Name: "Updates"},
			{Name: "Asks"},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	assert.Equal(t, "Manager 1:1", created.Name)
	assert.False(t, created.IsBuiltin)
	require.Len(t, created.Sections, 2)
	assert.Equal(t, 1, created.Sections[0].SortOrder)
	assert.Equal(t, 2, created.Sections[1].SortOrder)

	duplicate, err := svc.DuplicateTemplate(context.Background(), "default", "Default Copy")
	require.NoError(t, err)
	assert.Equal(t, "Default Copy", duplicate.Name)
	assert.False(t, duplicate.IsBuiltin)
	require.Len(t, duplicate.Sections, 2)

	_, err = svc.CreateTemplate(context.Background(), CreateTemplateInput{
		Name: "manager 1:1",
		Sections: []TemplateSectionInput{
			{Name: "Only section"},
		},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")

	override, err := svc.ResolveTemplate(context.Background(), "person-2", "default copy")
	require.NoError(t, err)
	assert.Equal(t, "Default Copy", override.Name)

	assigned, err := svc.ResolveTemplate(context.Background(), "person-2", "")
	require.NoError(t, err)
	assert.Equal(t, "career", assigned.Name)

	reportDefault, err := svc.ResolveTemplate(context.Background(), "person-1", "")
	require.NoError(t, err)
	assert.Equal(t, "default", reportDefault.Name)

	managerDefault, err := svc.ResolveTemplate(context.Background(), "person-3", "")
	require.NoError(t, err)
	assert.Equal(t, "upward", managerDefault.Name)

	_, err = svc.ResolveTemplate(context.Background(), "self-1", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "self")

	require.Len(t, repo.templates, 6)
}

func TestTemplateService_UpdateSectionsAssignAndDeleteProtection(t *testing.T) {
	svc, repo := newTemplateService()

	_, err := svc.CreateTemplate(context.Background(), CreateTemplateInput{
		Name: "project-sync",
		Sections: []TemplateSectionInput{
			{Name: "Wins"},
			{Name: "Risks"},
		},
	})
	require.NoError(t, err)

	updated, err := svc.UpdateTemplate(context.Background(), "career", UpdateTemplateInput{
		Name:        stringPtr("Career Growth"),
		Description: stringPtr("Updated description"),
	})
	require.NoError(t, err)
	assert.Equal(t, "Career Growth", updated.Name)
	assert.Equal(t, "Updated description", updated.Description)

	updated, err = svc.AddSection(context.Background(), AddTemplateSectionInput{
		TemplateName: "Career Growth",
		Name:         "Risks",
		After:        "Goal",
	})
	require.NoError(t, err)
	require.Len(t, updated.Sections, 4)
	assert.Equal(t, "Risks", updated.Sections[1].Name)
	assert.Equal(t, 2, updated.Sections[1].SortOrder)

	updated, err = svc.RenameSection(context.Background(), RenameTemplateSectionInput{
		TemplateName: "Career Growth",
		OldName:      "Risks",
		NewName:      "Open Risks",
	})
	require.NoError(t, err)
	assert.Equal(t, "Open Risks", updated.Sections[1].Name)

	updated, err = svc.MoveSection(context.Background(), MoveTemplateSectionInput{
		TemplateName: "Career Growth",
		Name:         "Action Items",
		Position:     1,
	})
	require.NoError(t, err)
	assert.Equal(t, "Action Items", updated.Sections[0].Name)
	assert.Equal(t, 1, updated.Sections[0].SortOrder)

	updated, err = svc.RemoveSection(context.Background(), "Career Growth", "Open Risks")
	require.NoError(t, err)
	require.Len(t, updated.Sections, 3)
	assert.Equal(t, "Goal", updated.Sections[1].Name)
	assert.Equal(t, 2, updated.Sections[1].SortOrder)

	assignment, err := svc.AssignTemplate(context.Background(), "alex", "project-sync")
	require.NoError(t, err)
	assert.Equal(t, "Alex Chen", assignment.Person.Name)
	assert.Equal(t, "project-sync", assignment.Template.Name)

	err = svc.DeleteTemplate(context.Background(), "project-sync")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "assigned")
	assert.Contains(t, err.Error(), "Alex Chen")

	repo.assignments = map[string]string{}
	err = svc.DeleteTemplate(context.Background(), "project-sync")
	require.NoError(t, err)

	repo.templates = []*db.MeetingTemplate{
		newTemplateFixture("template-last", "custom-last", "", false, "Only section"),
	}
	err = svc.DeleteTemplate(context.Background(), repo.templates[0].Name)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "last remaining")
}

func TestTemplateService_ListAndSuggestsAvailableNames(t *testing.T) {
	svc, _ := newTemplateService()

	templates, err := svc.ListTemplates(context.Background())
	require.NoError(t, err)
	require.Len(t, templates, 4)
	assert.Equal(t, "career", templates[0].Name)

	_, err = svc.GetTemplate(context.Background(), "missing")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Available templates")
	assert.Contains(t, err.Error(), "default")
}

func TestTemplateService_DeleteTemplateRejectsBuiltinTemplates(t *testing.T) {
	svc, repo := newTemplateService()

	err := svc.DeleteTemplate(context.Background(), "upward")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cannot delete built-in template")
	assert.Equal(t, 0, repo.deleteCalls)

	templates, listErr := svc.ListTemplates(context.Background())
	require.NoError(t, listErr)
	assert.Contains(t, templateNameList(templates), "upward")
}

func newTemplateService() (*TemplateService, *stubTemplateRepo) {
	repo := &stubTemplateRepo{
		persons: []*db.Person{
			newTemplatePerson("self-1", "Test User", "self"),
			newTemplatePerson("person-1", "Alex Chen", "report"),
			newTemplatePerson("person-2", "Jordan Miles", "peer"),
			newTemplatePerson("person-3", "Jane Smith", "manager"),
		},
		templates: []*db.MeetingTemplate{
			newTemplateFixture("template-1", "default", "", true, "Catch-up", "Action Items"),
			newTemplateFixture("template-2", "career", "", true, "Goal", "Reality", "Action Items"),
			newTemplateFixture("template-3", "first-1:1", "", true, "Introductions"),
			newTemplateFixture("template-4", "upward", "", true, "Updates", "Asks"),
		},
		assignments: map[string]string{
			"person-2": "template-2",
		},
	}
	return NewTemplateService(repo, repo), repo
}

type stubTemplateRepo struct {
	persons     []*db.Person
	templates   []*db.MeetingTemplate
	assignments map[string]string
	deleteCalls int
}

func (r *stubTemplateRepo) GetPersonByRelationship(_ context.Context, relationship string) (*db.Person, error) {
	for _, person := range r.persons {
		if person.Relationship == relationship {
			return clonePerson(person), nil
		}
	}
	return nil, nil
}

func (r *stubTemplateRepo) ListPersons(_ context.Context, includeInactive bool) ([]*db.Person, error) {
	out := make([]*db.Person, 0, len(r.persons))
	for _, person := range r.persons {
		if person.Relationship == "self" {
			continue
		}
		if !includeInactive && person.Status != "active" {
			continue
		}
		out = append(out, clonePerson(person))
	}
	return out, nil
}

func (r *stubTemplateRepo) ListTemplates(_ context.Context) ([]*db.MeetingTemplate, error) {
	return cloneTemplates(r.templates), nil
}

func (r *stubTemplateRepo) ListTemplateSections(
	_ context.Context,
	templateID string,
) ([]*db.MeetingTemplateSection, error) {
	for _, tmpl := range r.templates {
		if tmpl.ID == templateID {
			return cloneSections(tmpl.Sections), nil
		}
	}
	return nil, nil
}

func (r *stubTemplateRepo) InsertTemplate(_ context.Context, tmpl *db.MeetingTemplate) error {
	r.templates = append(r.templates, cloneTemplate(tmpl))
	return nil
}

func (r *stubTemplateRepo) UpdateTemplate(_ context.Context, tmpl *db.MeetingTemplate) error {
	for i, existing := range r.templates {
		if existing.ID == tmpl.ID {
			r.templates[i] = cloneTemplate(tmpl)
			return nil
		}
	}
	return fmt.Errorf("template %s not found", tmpl.ID)
}

func (r *stubTemplateRepo) ReplaceTemplateSections(
	_ context.Context,
	templateID string,
	sections []*db.MeetingTemplateSection,
) error {
	for _, tmpl := range r.templates {
		if tmpl.ID == templateID {
			tmpl.Sections = cloneSections(sections)
			tmpl.SectionCount = len(tmpl.Sections)
			return nil
		}
	}
	return fmt.Errorf("template %s not found", templateID)
}

func (r *stubTemplateRepo) DeleteTemplate(_ context.Context, templateID string) error {
	for i, tmpl := range r.templates {
		if tmpl.ID == templateID {
			r.deleteCalls++
			r.templates = append(r.templates[:i], r.templates[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("template %s not found", templateID)
}

func (r *stubTemplateRepo) CountTemplates(_ context.Context) (int, error) {
	return len(r.templates), nil
}

func (r *stubTemplateRepo) ListAssignedPersons(_ context.Context, templateID string) ([]*db.Person, error) {
	var out []*db.Person
	for personID, assignedTemplateID := range r.assignments {
		if assignedTemplateID != templateID {
			continue
		}
		for _, person := range r.persons {
			if person.ID == personID {
				out = append(out, clonePerson(person))
			}
		}
	}
	return out, nil
}

func (r *stubTemplateRepo) AssignTemplateToPerson(_ context.Context, personID string, templateID string) error {
	r.assignments[personID] = templateID
	return nil
}

func (r *stubTemplateRepo) GetAssignedTemplateForPerson(
	_ context.Context,
	personID string,
) (*db.MeetingTemplate, error) {
	templateID, ok := r.assignments[personID]
	if !ok {
		return nil, nil
	}
	for _, tmpl := range r.templates {
		if tmpl.ID == templateID {
			return cloneTemplate(tmpl), nil
		}
	}
	return nil, nil
}

func newTemplatePerson(id string, name string, relationship string) *db.Person {
	now := fixedTemplateNow()
	return &db.Person{
		ID:           id,
		Name:         name,
		Relationship: relationship,
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func newTemplateFixture(
	id string,
	name string,
	description string,
	isBuiltin bool,
	sectionNames ...string,
) *db.MeetingTemplate {
	now := fixedTemplateNow()
	sections := make([]*db.MeetingTemplateSection, 0, len(sectionNames))
	for i, sectionName := range sectionNames {
		sections = append(sections, &db.MeetingTemplateSection{
			ID:          fmt.Sprintf("%s-section-%d", id, i+1),
			TemplateID:  id,
			Name:        sectionName,
			SortOrder:   i + 1,
			Description: "",
		})
	}
	return &db.MeetingTemplate{
		ID:           id,
		Name:         name,
		Description:  description,
		IsBuiltin:    isBuiltin,
		SectionCount: len(sections),
		Sections:     sections,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

func fixedTemplateNow() time.Time {
	return time.Date(2026, 4, 3, 11, 0, 0, 0, time.UTC)
}

func cloneTemplates(in []*db.MeetingTemplate) []*db.MeetingTemplate {
	out := make([]*db.MeetingTemplate, 0, len(in))
	for _, tmpl := range in {
		out = append(out, cloneTemplate(tmpl))
	}
	return out
}

func cloneTemplate(in *db.MeetingTemplate) *db.MeetingTemplate {
	if in == nil {
		return nil
	}
	out := *in
	out.Sections = cloneSections(in.Sections)
	return &out
}

func cloneSections(in []*db.MeetingTemplateSection) []*db.MeetingTemplateSection {
	out := make([]*db.MeetingTemplateSection, 0, len(in))
	for _, section := range in {
		copy := *section
		out = append(out, &copy)
	}
	return out
}

func clonePerson(in *db.Person) *db.Person {
	if in == nil {
		return nil
	}
	copy := *in
	return &copy
}

func stringPtr(v string) *string {
	return &v
}
