package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// MeetingTemplate represents a meeting template plus optional loaded sections.
type MeetingTemplate struct {
	ID           string
	Name         string
	Description  string
	IsBuiltin    bool
	SectionCount int
	Sections     []*MeetingTemplateSection
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// MeetingTemplateSection represents a single ordered template section.
type MeetingTemplateSection struct {
	ID          string
	TemplateID  string
	Name        string
	Description string
	SortOrder   int
}

// TemplateRepository defines data access for meeting templates and assignments.
type TemplateRepository interface {
	ListTemplates(ctx context.Context) ([]*MeetingTemplate, error)
	GetTemplateByName(ctx context.Context, name string) (*MeetingTemplate, error)
	ListTemplateSections(ctx context.Context, templateID string) ([]*MeetingTemplateSection, error)
	InsertTemplate(ctx context.Context, tmpl *MeetingTemplate) error
	UpdateTemplate(ctx context.Context, tmpl *MeetingTemplate) error
	ReplaceTemplateSections(ctx context.Context, templateID string, sections []*MeetingTemplateSection) error
	DeleteTemplate(ctx context.Context, templateID string) error
	CountTemplates(ctx context.Context) (int, error)
	ListAssignedPersons(ctx context.Context, templateID string) ([]*Person, error)
	AssignTemplateToPerson(ctx context.Context, personID string, templateID string) error
	GetAssignedTemplateForPerson(ctx context.Context, personID string) (*MeetingTemplate, error)
}

type templateRepository struct {
	conn *sql.DB
}

// NewTemplateRepository returns a SQLite-backed TemplateRepository.
func NewTemplateRepository(conn *sql.DB) TemplateRepository {
	return &templateRepository{conn: conn}
}

func (r *templateRepository) ListTemplates(ctx context.Context) ([]*MeetingTemplate, error) {
	const query = `
		SELECT mt.id, mt.name, COALESCE(mt.description, ''), mt.is_builtin,
		       mt.created_at, mt.updated_at, COUNT(mts.id) AS section_count
		FROM meeting_templates mt
		LEFT JOIN meeting_template_sections mts ON mts.template_id = mt.id
		GROUP BY mt.id, mt.name, mt.description, mt.is_builtin, mt.created_at, mt.updated_at
		ORDER BY LOWER(mt.name), mt.id`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list templates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var templates []*MeetingTemplate
	for rows.Next() {
		tmpl, err := scanMeetingTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, tmpl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list templates rows: %w", err)
	}
	return templates, nil
}

func (r *templateRepository) GetTemplateByName(ctx context.Context, name string) (*MeetingTemplate, error) {
	const query = `
		SELECT mt.id, mt.name, COALESCE(mt.description, ''), mt.is_builtin,
		       mt.created_at, mt.updated_at, COUNT(mts.id) AS section_count
		FROM meeting_templates mt
		LEFT JOIN meeting_template_sections mts ON mts.template_id = mt.id
		WHERE LOWER(mt.name) = LOWER(?)
		GROUP BY mt.id, mt.name, mt.description, mt.is_builtin, mt.created_at, mt.updated_at
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, name)
	tmpl, err := scanMeetingTemplate(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get template by name: %w", err)
	}
	sections, err := r.ListTemplateSections(ctx, tmpl.ID)
	if err != nil {
		return nil, fmt.Errorf("get template by name: %w", err)
	}
	tmpl.Sections = sections
	tmpl.SectionCount = len(sections)
	return tmpl, nil
}

func (r *templateRepository) ListTemplateSections(
	ctx context.Context,
	templateID string,
) ([]*MeetingTemplateSection, error) {
	const query = `
		SELECT id, template_id, name, COALESCE(description, ''), sort_order
		FROM meeting_template_sections
		WHERE template_id = ?
		ORDER BY sort_order ASC, id ASC`

	rows, err := r.conn.QueryContext(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("list template sections: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var sections []*MeetingTemplateSection
	for rows.Next() {
		section, err := scanMeetingTemplateSection(rows)
		if err != nil {
			return nil, err
		}
		sections = append(sections, section)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list template sections rows: %w", err)
	}
	return sections, nil
}

func (r *templateRepository) InsertTemplate(ctx context.Context, tmpl *MeetingTemplate) error {
	const query = `
		INSERT INTO meeting_templates (id, name, description, is_builtin, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`

	_, err := r.conn.ExecContext(
		ctx,
		query,
		tmpl.ID,
		tmpl.Name,
		nullableStr(tmpl.Description),
		boolToInt(tmpl.IsBuiltin),
		tmpl.CreatedAt.UTC().Format(time.RFC3339),
		tmpl.UpdatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert template: %w", err)
	}
	return nil
}

func (r *templateRepository) UpdateTemplate(ctx context.Context, tmpl *MeetingTemplate) error {
	const query = `
		UPDATE meeting_templates
		SET name = ?, description = ?, updated_at = ?
		WHERE id = ?`

	result, err := r.conn.ExecContext(
		ctx,
		query,
		tmpl.Name,
		nullableStr(tmpl.Description),
		tmpl.UpdatedAt.UTC().Format(time.RFC3339),
		tmpl.ID,
	)
	if err != nil {
		return fmt.Errorf("update template: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update template rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("update template: no rows updated for id %s", tmpl.ID)
	}
	return nil
}

func (r *templateRepository) ReplaceTemplateSections(
	ctx context.Context,
	templateID string,
	sections []*MeetingTemplateSection,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replace template sections tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM meeting_template_sections WHERE template_id = ?`,
		templateID,
	); err != nil {
		return fmt.Errorf("delete template sections: %w", err)
	}
	for _, section := range sections {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO meeting_template_sections (id, template_id, name, description, sort_order)
			 VALUES (?, ?, ?, ?, ?)`,
			section.ID,
			templateID,
			section.Name,
			nullableStr(section.Description),
			section.SortOrder,
		); err != nil {
			return fmt.Errorf("insert template section: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replace template sections tx: %w", err)
	}
	return nil
}

func (r *templateRepository) DeleteTemplate(ctx context.Context, templateID string) error {
	result, err := r.conn.ExecContext(ctx, `DELETE FROM meeting_templates WHERE id = ?`, templateID)
	if err != nil {
		return fmt.Errorf("delete template: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete template rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("delete template: no rows deleted for id %s", templateID)
	}
	return nil
}

func (r *templateRepository) CountTemplates(ctx context.Context) (int, error) {
	row := r.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM meeting_templates`)
	var count int
	if err := row.Scan(&count); err != nil {
		return 0, fmt.Errorf("count templates: %w", err)
	}
	return count, nil
}

func (r *templateRepository) ListAssignedPersons(ctx context.Context, templateID string) ([]*Person, error) {
	const query = `
		SELECT p.id, p.name, COALESCE(p.role, ''), COALESCE(p.level, ''), p.relationship,
		       COALESCE(p.start_date, ''), p.status, p.next_meeting_at, p.meeting_cadence_days,
		       p.created_at, p.updated_at
		FROM person_meeting_template pmt
		INNER JOIN persons p ON p.id = pmt.person_id
		WHERE pmt.template_id = ?
		ORDER BY LOWER(p.name), p.id`

	rows, err := r.conn.QueryContext(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("list assigned persons: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var persons []*Person
	for rows.Next() {
		person, err := scanTemplatePerson(rows)
		if err != nil {
			return nil, err
		}
		persons = append(persons, person)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list assigned persons rows: %w", err)
	}
	return persons, nil
}

func (r *templateRepository) AssignTemplateToPerson(ctx context.Context, personID string, templateID string) error {
	const query = `
		INSERT INTO person_meeting_template (person_id, template_id)
		VALUES (?, ?)
		ON CONFLICT(person_id) DO UPDATE SET template_id = excluded.template_id`

	if _, err := r.conn.ExecContext(ctx, query, personID, templateID); err != nil {
		return fmt.Errorf("assign template to person: %w", err)
	}
	return nil
}

func (r *templateRepository) GetAssignedTemplateForPerson(
	ctx context.Context,
	personID string,
) (*MeetingTemplate, error) {
	const query = `
		SELECT mt.id, mt.name, COALESCE(mt.description, ''), mt.is_builtin,
		       mt.created_at, mt.updated_at, COUNT(mts.id) AS section_count
		FROM person_meeting_template pmt
		INNER JOIN meeting_templates mt ON mt.id = pmt.template_id
		LEFT JOIN meeting_template_sections mts ON mts.template_id = mt.id
		WHERE pmt.person_id = ?
		GROUP BY mt.id, mt.name, mt.description, mt.is_builtin, mt.created_at, mt.updated_at
		LIMIT 1`

	row := r.conn.QueryRowContext(ctx, query, personID)
	tmpl, err := scanMeetingTemplate(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get assigned template: %w", err)
	}
	return tmpl, nil
}

func scanMeetingTemplate(scanner interface {
	Scan(dest ...any) error
}) (*MeetingTemplate, error) {
	tmpl := &MeetingTemplate{}
	var createdAt string
	var updatedAt string
	var isBuiltin int

	if err := scanner.Scan(
		&tmpl.ID,
		&tmpl.Name,
		&tmpl.Description,
		&isBuiltin,
		&createdAt,
		&updatedAt,
		&tmpl.SectionCount,
	); err != nil {
		return nil, err
	}
	tmpl.IsBuiltin = isBuiltin == 1

	var err error
	tmpl.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse meeting_templates.created_at: %w", err)
	}
	tmpl.UpdatedAt, err = time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse meeting_templates.updated_at: %w", err)
	}
	return tmpl, nil
}

func scanMeetingTemplateSection(scanner interface {
	Scan(dest ...any) error
}) (*MeetingTemplateSection, error) {
	section := &MeetingTemplateSection{}
	if err := scanner.Scan(
		&section.ID,
		&section.TemplateID,
		&section.Name,
		&section.Description,
		&section.SortOrder,
	); err != nil {
		return nil, fmt.Errorf("scan template section: %w", err)
	}
	return section, nil
}

func scanTemplatePerson(scanner interface {
	Scan(dest ...any) error
}) (*Person, error) {
	person := &Person{}
	var createdAt, updatedAt string
	var nextMeetingAt *string
	var meetingCadenceDays *int
	if err := scanner.Scan(
		&person.ID,
		&person.Name,
		&person.Role,
		&person.Level,
		&person.Relationship,
		&person.StartDate,
		&person.Status,
		&nextMeetingAt,
		&meetingCadenceDays,
		&createdAt,
		&updatedAt,
	); err != nil {
		return nil, fmt.Errorf("scan person row: %w", err)
	}
	if err := parsePersonTimestamps(person, createdAt, updatedAt, nextMeetingAt); err != nil {
		return nil, err
	}
	person.MeetingCadenceDays = meetingCadenceDays
	return person, nil
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
