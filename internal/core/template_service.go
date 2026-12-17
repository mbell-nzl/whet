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

// TemplateSectionInput captures user-supplied section fields.
type TemplateSectionInput struct {
	Name        string
	Description string
}

// CreateTemplateInput holds template creation fields.
type CreateTemplateInput struct {
	Name        string
	Description string
	Sections    []TemplateSectionInput
}

// UpdateTemplateInput holds editable template metadata fields.
type UpdateTemplateInput struct {
	Name        *string
	Description *string
}

// AddTemplateSectionInput holds section insertion fields.
type AddTemplateSectionInput struct {
	TemplateName string
	Name         string
	Description  string
	After        string
}

// RenameTemplateSectionInput holds section rename fields.
type RenameTemplateSectionInput struct {
	TemplateName string
	OldName      string
	NewName      string
}

// MoveTemplateSectionInput holds section reordering fields.
type MoveTemplateSectionInput struct {
	TemplateName string
	Name         string
	Position     int
}

// TemplateAssignmentResult returns the assigned template and resolved person.
type TemplateAssignmentResult struct {
	Person   *db.Person
	Template *db.MeetingTemplate
}

type templateRepository interface {
	ListTemplates(ctx context.Context) ([]*db.MeetingTemplate, error)
	ListTemplateSections(ctx context.Context, templateID string) ([]*db.MeetingTemplateSection, error)
	InsertTemplate(ctx context.Context, tmpl *db.MeetingTemplate) error
	UpdateTemplate(ctx context.Context, tmpl *db.MeetingTemplate) error
	ReplaceTemplateSections(ctx context.Context, templateID string, sections []*db.MeetingTemplateSection) error
	DeleteTemplate(ctx context.Context, templateID string) error
	CountTemplates(ctx context.Context) (int, error)
	ListAssignedPersons(ctx context.Context, templateID string) ([]*db.Person, error)
	AssignTemplateToPerson(ctx context.Context, personID string, templateID string) error
	GetAssignedTemplateForPerson(ctx context.Context, personID string) (*db.MeetingTemplate, error)
}

// TemplateService validates and shapes meeting-template workflows.
type TemplateService struct {
	people    personResolverRepo
	templates templateRepository
	now       func() time.Time
}

// NewTemplateService creates a TemplateService backed by repositories.
func NewTemplateService(people personResolverRepo, templates templateRepository) *TemplateService {
	return &TemplateService{
		people:    people,
		templates: templates,
		now:       time.Now,
	}
}

func (s *TemplateService) ListTemplates(ctx context.Context) ([]*db.MeetingTemplate, error) {
	templates, err := s.templates.ListTemplates(ctx)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	slices.SortFunc(templates, compareTemplatesByName)
	return templates, nil
}

func (s *TemplateService) GetTemplate(ctx context.Context, name string) (*db.MeetingTemplate, error) {
	return s.loadTemplateByName(ctx, name)
}

func (s *TemplateService) CreateTemplate(ctx context.Context, input CreateTemplateInput) (*db.MeetingTemplate, error) {
	name, err := normalizeTemplateName(input.Name)
	if err != nil {
		return nil, err
	}
	sections, err := buildSections(name, input.Sections)
	if err != nil {
		return nil, err
	}
	if err := s.ensureTemplateNameAvailable(ctx, name, ""); err != nil {
		return nil, err
	}

	now := s.now().UTC()
	tmpl := &db.MeetingTemplate{
		ID:           uuid.NewString(),
		Name:         name,
		Description:  strings.TrimSpace(input.Description),
		IsBuiltin:    false,
		SectionCount: len(sections),
		Sections:     cloneTemplateSections(sections),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.templates.InsertTemplate(ctx, tmpl); err != nil {
		return nil, fmt.Errorf("create template: %w", err)
	}
	if err := s.templates.ReplaceTemplateSections(ctx, tmpl.ID, sections); err != nil {
		return nil, fmt.Errorf("create template sections: %w", err)
	}
	return s.loadTemplateByName(ctx, name)
}

func (s *TemplateService) DuplicateTemplate(
	ctx context.Context,
	sourceName string,
	newName string,
) (*db.MeetingTemplate, error) {
	source, err := s.loadTemplateByName(ctx, sourceName)
	if err != nil {
		return nil, err
	}
	return s.CreateTemplate(ctx, CreateTemplateInput{
		Name:        newName,
		Description: source.Description,
		Sections:    sectionsToInputs(source.Sections),
	})
}

func (s *TemplateService) UpdateTemplate(
	ctx context.Context,
	currentName string,
	input UpdateTemplateInput,
) (*db.MeetingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, currentName)
	if err != nil {
		return nil, err
	}
	if input.Name == nil && input.Description == nil {
		return nil, fmt.Errorf("at least one update flag is required")
	}

	if input.Name != nil {
		name, err := normalizeTemplateName(*input.Name)
		if err != nil {
			return nil, err
		}
		if err := s.ensureTemplateNameAvailable(ctx, name, tmpl.ID); err != nil {
			return nil, err
		}
		tmpl.Name = name
	}
	if input.Description != nil {
		tmpl.Description = strings.TrimSpace(*input.Description)
	}
	tmpl.UpdatedAt = s.now().UTC()

	if err := s.templates.UpdateTemplate(ctx, tmpl); err != nil {
		return nil, fmt.Errorf("update template: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

func (s *TemplateService) AddSection(ctx context.Context, input AddTemplateSectionInput) (*db.MeetingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, input.TemplateName)
	if err != nil {
		return nil, err
	}
	sectionName, err := normalizeTemplateSectionName(input.Name)
	if err != nil {
		return nil, err
	}
	if findSectionIndex(tmpl.Sections, sectionName) >= 0 {
		return nil, fmt.Errorf("section %q already exists on template %q", sectionName, tmpl.Name)
	}

	insertAt := len(tmpl.Sections)
	if strings.TrimSpace(input.After) != "" {
		afterIndex := findSectionIndex(tmpl.Sections, input.After)
		if afterIndex < 0 {
			return nil, missingSectionError(input.After, tmpl.Sections)
		}
		insertAt = afterIndex + 1
	}

	sections := cloneTemplateSections(tmpl.Sections)
	section := &db.MeetingTemplateSection{
		ID:          uuid.NewString(),
		TemplateID:  tmpl.ID,
		Name:        sectionName,
		Description: strings.TrimSpace(input.Description),
	}
	sections = append(sections, nil)
	copy(sections[insertAt+1:], sections[insertAt:])
	sections[insertAt] = section
	renumberSections(sections, tmpl.ID)

	if err := s.templates.ReplaceTemplateSections(ctx, tmpl.ID, sections); err != nil {
		return nil, fmt.Errorf("add template section: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

func (s *TemplateService) RemoveSection(
	ctx context.Context,
	templateName string,
	sectionName string,
) (*db.MeetingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, templateName)
	if err != nil {
		return nil, err
	}
	index := findSectionIndex(tmpl.Sections, sectionName)
	if index < 0 {
		return nil, missingSectionError(sectionName, tmpl.Sections)
	}

	sections := cloneTemplateSections(tmpl.Sections)
	sections = append(sections[:index], sections[index+1:]...)
	renumberSections(sections, tmpl.ID)

	if err := s.templates.ReplaceTemplateSections(ctx, tmpl.ID, sections); err != nil {
		return nil, fmt.Errorf("remove template section: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

func (s *TemplateService) RenameSection(
	ctx context.Context,
	input RenameTemplateSectionInput,
) (*db.MeetingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, input.TemplateName)
	if err != nil {
		return nil, err
	}
	index := findSectionIndex(tmpl.Sections, input.OldName)
	if index < 0 {
		return nil, missingSectionError(input.OldName, tmpl.Sections)
	}
	newName, err := normalizeTemplateSectionName(input.NewName)
	if err != nil {
		return nil, err
	}
	if otherIndex := findSectionIndex(tmpl.Sections, newName); otherIndex >= 0 && otherIndex != index {
		return nil, fmt.Errorf("section %q already exists on template %q", newName, tmpl.Name)
	}

	sections := cloneTemplateSections(tmpl.Sections)
	sections[index].Name = newName
	if err := s.templates.ReplaceTemplateSections(ctx, tmpl.ID, sections); err != nil {
		return nil, fmt.Errorf("rename template section: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

func (s *TemplateService) MoveSection(
	ctx context.Context,
	input MoveTemplateSectionInput,
) (*db.MeetingTemplate, error) {
	tmpl, err := s.loadTemplateByName(ctx, input.TemplateName)
	if err != nil {
		return nil, err
	}
	if input.Position < 1 || input.Position > len(tmpl.Sections) {
		return nil, fmt.Errorf("position must be between 1 and %d", len(tmpl.Sections))
	}
	index := findSectionIndex(tmpl.Sections, input.Name)
	if index < 0 {
		return nil, missingSectionError(input.Name, tmpl.Sections)
	}

	sections := cloneTemplateSections(tmpl.Sections)
	section := sections[index]
	sections = append(sections[:index], sections[index+1:]...)
	insertAt := input.Position - 1
	sections = append(sections, nil)
	copy(sections[insertAt+1:], sections[insertAt:])
	sections[insertAt] = section
	renumberSections(sections, tmpl.ID)

	if err := s.templates.ReplaceTemplateSections(ctx, tmpl.ID, sections); err != nil {
		return nil, fmt.Errorf("move template section: %w", err)
	}
	return s.loadTemplateByName(ctx, tmpl.Name)
}

func (s *TemplateService) DeleteTemplate(ctx context.Context, name string) error {
	tmpl, err := s.loadTemplateByName(ctx, name)
	if err != nil {
		return err
	}
	if tmpl.IsBuiltin {
		return fmt.Errorf("cannot delete built-in template %q", tmpl.Name)
	}
	count, err := s.templates.CountTemplates(ctx)
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	if count <= 1 {
		return fmt.Errorf("cannot delete the last remaining template")
	}
	persons, err := s.templates.ListAssignedPersons(ctx, tmpl.ID)
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	if len(persons) > 0 {
		return fmt.Errorf("cannot delete template %q; assigned persons: %s", tmpl.Name, personNameList(persons))
	}
	if err := s.templates.DeleteTemplate(ctx, tmpl.ID); err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	return nil
}

func (s *TemplateService) AssignTemplate(
	ctx context.Context,
	personRef string,
	templateName string,
) (*TemplateAssignmentResult, error) {
	person, err := resolvePerson(ctx, s.people, personRef)
	if err != nil {
		return nil, err
	}
	if person.Relationship == "self" {
		return nil, fmt.Errorf("self does not use meeting templates")
	}
	tmpl, err := s.loadTemplateByName(ctx, templateName)
	if err != nil {
		return nil, err
	}
	if err := s.templates.AssignTemplateToPerson(ctx, person.ID, tmpl.ID); err != nil {
		return nil, fmt.Errorf("assign template: %w", err)
	}
	return &TemplateAssignmentResult{Person: person, Template: tmpl}, nil
}

func (s *TemplateService) ResolveTemplate(
	ctx context.Context,
	personID string,
	overrideName string,
) (*db.MeetingTemplate, error) {
	if strings.TrimSpace(overrideName) != "" {
		return s.loadTemplateByName(ctx, overrideName)
	}
	assigned, err := s.templates.GetAssignedTemplateForPerson(ctx, strings.TrimSpace(personID))
	if err != nil {
		return nil, fmt.Errorf("resolve template: %w", err)
	}
	if assigned != nil {
		return s.attachSections(ctx, assigned)
	}
	person, err := s.loadPersonByID(ctx, personID)
	if err != nil {
		return nil, err
	}
	defaultName, err := relationshipDefaultTemplate(person.Relationship)
	if err != nil {
		return nil, err
	}
	return s.loadTemplateByName(ctx, defaultName)
}

func (s *TemplateService) attachSections(ctx context.Context, tmpl *db.MeetingTemplate) (*db.MeetingTemplate, error) {
	sections, err := s.templates.ListTemplateSections(ctx, tmpl.ID)
	if err != nil {
		return nil, fmt.Errorf("load template sections: %w", err)
	}
	out := *tmpl
	out.Sections = sections
	out.SectionCount = len(sections)
	return &out, nil
}

func (s *TemplateService) loadTemplateByName(ctx context.Context, name string) (*db.MeetingTemplate, error) {
	query, err := normalizeTemplateName(name)
	if err != nil {
		return nil, err
	}
	templates, err := s.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	for _, tmpl := range templates {
		if strings.EqualFold(tmpl.Name, query) {
			return s.attachSections(ctx, tmpl)
		}
	}
	return nil, missingTemplateError(name, templates)
}

func (s *TemplateService) ensureTemplateNameAvailable(ctx context.Context, name string, currentID string) error {
	templates, err := s.ListTemplates(ctx)
	if err != nil {
		return err
	}
	for _, tmpl := range templates {
		if tmpl.ID == currentID {
			continue
		}
		if strings.EqualFold(tmpl.Name, name) {
			return fmt.Errorf("template %q already exists", name)
		}
	}
	return nil
}

func (s *TemplateService) loadPersonByID(ctx context.Context, personID string) (*db.Person, error) {
	trimmedID := strings.TrimSpace(personID)
	if trimmedID == "" {
		return nil, fmt.Errorf("person id is required")
	}
	persons, err := loadResolvablePersons(ctx, s.people)
	if err != nil {
		return nil, fmt.Errorf("load person for template resolution: %w", err)
	}
	for _, person := range persons {
		if person.ID == trimmedID {
			return person, nil
		}
	}
	return nil, fmt.Errorf("person %q was not found", trimmedID)
}

func buildSections(templateName string, inputs []TemplateSectionInput) ([]*db.MeetingTemplateSection, error) {
	if len(inputs) == 0 {
		return nil, fmt.Errorf("at least one section is required")
	}
	sections := make([]*db.MeetingTemplateSection, 0, len(inputs))
	seen := make(map[string]struct{}, len(inputs))
	for i, input := range inputs {
		name, err := normalizeTemplateSectionName(input.Name)
		if err != nil {
			return nil, err
		}
		key := strings.ToLower(name)
		if _, ok := seen[key]; ok {
			return nil, fmt.Errorf("section %q already exists on template %q", name, templateName)
		}
		seen[key] = struct{}{}
		sections = append(sections, &db.MeetingTemplateSection{
			ID:          uuid.NewString(),
			Name:        name,
			Description: strings.TrimSpace(input.Description),
			SortOrder:   i + 1,
		})
	}
	return sections, nil
}

func sectionsToInputs(sections []*db.MeetingTemplateSection) []TemplateSectionInput {
	out := make([]TemplateSectionInput, 0, len(sections))
	for _, section := range sections {
		out = append(out, TemplateSectionInput{Name: section.Name, Description: section.Description})
	}
	return out
}

func cloneTemplateSections(sections []*db.MeetingTemplateSection) []*db.MeetingTemplateSection {
	out := make([]*db.MeetingTemplateSection, 0, len(sections))
	for _, section := range sections {
		copy := *section
		out = append(out, &copy)
	}
	return out
}

func renumberSections(sections []*db.MeetingTemplateSection, templateID string) {
	for i, section := range sections {
		section.TemplateID = templateID
		section.SortOrder = i + 1
		if strings.TrimSpace(section.ID) == "" {
			section.ID = uuid.NewString()
		}
	}
}

func findSectionIndex(sections []*db.MeetingTemplateSection, name string) int {
	query := strings.TrimSpace(name)
	for i, section := range sections {
		if strings.EqualFold(section.Name, query) {
			return i
		}
	}
	return -1
}

func relationshipDefaultTemplate(relationship string) (string, error) {
	switch relationship {
	case "report", "peer":
		return "default", nil
	case "manager", "skip_level":
		return "upward", nil
	case "self":
		return "", fmt.Errorf("self does not use meeting templates")
	default:
		return "", fmt.Errorf("unsupported relationship %q for template resolution", relationship)
	}
}

func normalizeTemplateName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("template name is required")
	}
	return trimmed, nil
}

func normalizeTemplateSectionName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", fmt.Errorf("section name is required")
	}
	return trimmed, nil
}

func compareTemplatesByName(a, b *db.MeetingTemplate) int {
	if cmp := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); cmp != 0 {
		return cmp
	}
	return strings.Compare(a.ID, b.ID)
}

func templateNameList(templates []*db.MeetingTemplate) string {
	names := make([]string, 0, len(templates))
	for _, tmpl := range templates {
		names = append(names, tmpl.Name)
	}
	return strings.Join(names, ", ")
}

func personNameList(persons []*db.Person) string {
	names := make([]string, 0, len(persons))
	for _, person := range persons {
		names = append(names, person.Name)
	}
	return strings.Join(names, ", ")
}

func sectionList(sections []*db.MeetingTemplateSection) string {
	names := make([]string, 0, len(sections))
	for _, section := range sections {
		names = append(names, section.Name)
	}
	return strings.Join(names, ", ")
}

func missingSectionError(name string, sections []*db.MeetingTemplateSection) error {
	return fmt.Errorf(
		"section %q was not found. Valid sections: %s",
		strings.TrimSpace(name),
		sectionList(sections),
	)
}

func missingTemplateError(name string, templates []*db.MeetingTemplate) error {
	return fmt.Errorf(
		"template %q was not found. Available templates: %s",
		strings.TrimSpace(name),
		templateNameList(templates),
	)
}
