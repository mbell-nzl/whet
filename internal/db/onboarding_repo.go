package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// OnboardingTemplate represents an onboarding template plus optional milestones.
type OnboardingTemplate struct {
	ID             string
	Name           string
	Description    string
	IsBuiltin      bool
	MilestoneCount int
	Milestones     []*OnboardingTemplateMilestone
	CreatedAt      time.Time
}

// OnboardingTemplateMilestone is one ordered milestone on an onboarding template.
type OnboardingTemplateMilestone struct {
	ID            string
	TemplateID    string
	Title         string
	Description   string
	Category      string
	DaysFromStart int
	SortOrder     int
}

// OnboardingPlan represents one person's assigned onboarding plan.
type OnboardingPlan struct {
	ID           string
	PersonID     string
	PersonName   string
	TemplateID   string
	TemplateName string
	Status       string
	Milestones   []*OnboardingMilestone
	CreatedAt    time.Time
}

// OnboardingMilestone represents one milestone on an assigned onboarding plan.
type OnboardingMilestone struct {
	ID            string
	PlanID        string
	Title         string
	Description   string
	Category      string
	ExpectedDate  string
	Status        string
	CompletedAt   *time.Time
	LinkedNoteIDs []string
	SortOrder     int
}

// OnboardingRepository defines data access for onboarding templates.
type OnboardingRepository interface {
	ListTemplates(ctx context.Context) ([]*OnboardingTemplate, error)
	ListTemplateMilestones(ctx context.Context, templateID string) ([]*OnboardingTemplateMilestone, error)
	InsertTemplate(ctx context.Context, tmpl *OnboardingTemplate) error
	UpdateTemplate(ctx context.Context, tmpl *OnboardingTemplate) error
	ReplaceTemplateMilestones(ctx context.Context, templateID string, milestones []*OnboardingTemplateMilestone) error
	ResolveTemplateMilestoneID(ctx context.Context, prefix string) (string, error)
	GetTemplateMilestone(ctx context.Context, milestoneID string) (*OnboardingTemplateMilestone, error)
	CreatePlan(ctx context.Context, plan *OnboardingPlan, milestones []*OnboardingMilestone) error
	GetActivePlanByPerson(ctx context.Context, personID string) (*OnboardingPlan, error)
	GetLatestPlanByPerson(ctx context.Context, personID string) (*OnboardingPlan, error)
	ListActivePlansByPeople(ctx context.Context, personIDs []string) (map[string]*OnboardingPlan, error)
	ListPlanMilestones(ctx context.Context, planID string) ([]*OnboardingMilestone, error)
	ListPlanMilestonesByPlans(ctx context.Context, planIDs []string) (map[string][]*OnboardingMilestone, error)
	CompletePlanMilestone(
		ctx context.Context,
		planID string,
		milestoneID string,
		completedAt time.Time,
		noteIDs []string,
		completePlan bool,
	) error
}

type onboardingRepository struct {
	conn *sql.DB
}

// NewOnboardingRepository returns a SQLite-backed OnboardingRepository.
func NewOnboardingRepository(conn *sql.DB) OnboardingRepository {
	return &onboardingRepository{conn: conn}
}

func (r *onboardingRepository) ListTemplates(ctx context.Context) ([]*OnboardingTemplate, error) {
	const query = `
		SELECT ot.id, ot.name, COALESCE(ot.description, ''), ot.created_at, COUNT(otm.id) AS milestone_count
		FROM onboarding_templates ot
		LEFT JOIN onboarding_template_milestones otm ON otm.template_id = ot.id
		GROUP BY ot.id, ot.name, ot.description, ot.created_at
		ORDER BY LOWER(ot.name), ot.id`

	rows, err := r.conn.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list onboarding templates: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var templates []*OnboardingTemplate
	for rows.Next() {
		tmpl, err := scanOnboardingTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, tmpl)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list onboarding templates rows: %w", err)
	}
	return templates, nil
}

func (r *onboardingRepository) ListTemplateMilestones(
	ctx context.Context,
	templateID string,
) ([]*OnboardingTemplateMilestone, error) {
	const query = `
		SELECT id, template_id, title, COALESCE(description, ''), COALESCE(category, ''), days_from_start, sort_order
		FROM onboarding_template_milestones
		WHERE template_id = ?
		ORDER BY sort_order ASC, id ASC`

	rows, err := r.conn.QueryContext(ctx, query, templateID)
	if err != nil {
		return nil, fmt.Errorf("list onboarding milestones: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var milestones []*OnboardingTemplateMilestone
	for rows.Next() {
		milestone, err := scanOnboardingTemplateMilestone(rows)
		if err != nil {
			return nil, err
		}
		milestones = append(milestones, milestone)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list onboarding milestones rows: %w", err)
	}
	return milestones, nil
}

func (r *onboardingRepository) InsertTemplate(ctx context.Context, tmpl *OnboardingTemplate) error {
	const query = `
		INSERT INTO onboarding_templates (id, name, description, created_at)
		VALUES (?, ?, ?, ?)`

	_, err := r.conn.ExecContext(
		ctx,
		query,
		tmpl.ID,
		tmpl.Name,
		nullableStr(tmpl.Description),
		tmpl.CreatedAt.UTC().Format(time.RFC3339),
	)
	if err != nil {
		return fmt.Errorf("insert onboarding template: %w", err)
	}
	return nil
}

func (r *onboardingRepository) UpdateTemplate(ctx context.Context, tmpl *OnboardingTemplate) error {
	const query = `
		UPDATE onboarding_templates
		SET name = ?, description = ?
		WHERE id = ?`

	_, err := r.conn.ExecContext(
		ctx,
		query,
		tmpl.Name,
		nullableStr(tmpl.Description),
		tmpl.ID,
	)
	if err != nil {
		return fmt.Errorf("update onboarding template: %w", err)
	}
	return nil
}

func (r *onboardingRepository) ReplaceTemplateMilestones(
	ctx context.Context,
	templateID string,
	milestones []*OnboardingTemplateMilestone,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin replace onboarding milestones tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM onboarding_template_milestones WHERE template_id = ?`,
		templateID,
	); err != nil {
		return fmt.Errorf("delete onboarding milestones: %w", err)
	}
	for _, milestone := range milestones {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO onboarding_template_milestones
				(id, template_id, title, description, category, days_from_start, sort_order)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			milestone.ID,
			templateID,
			milestone.Title,
			nullableStr(milestone.Description),
			nullableStr(milestone.Category),
			milestone.DaysFromStart,
			milestone.SortOrder,
		); err != nil {
			return fmt.Errorf("insert onboarding milestone: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replace onboarding milestones tx: %w", err)
	}
	return nil
}

func (r *onboardingRepository) ResolveTemplateMilestoneID(
	ctx context.Context,
	prefix string,
) (string, error) {
	trimmedPrefix := strings.TrimSpace(prefix)
	if trimmedPrefix == "" {
		return "", fmt.Errorf("milestone id is required")
	}

	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT id
		 FROM onboarding_template_milestones
		 WHERE id LIKE ?
		 ORDER BY id
		 LIMIT 6`,
		trimmedPrefix+"%",
	)
	if err != nil {
		return "", fmt.Errorf("resolve onboarding milestone id: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var matches []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", fmt.Errorf("scan onboarding milestone id: %w", err)
		}
		matches = append(matches, id)
	}
	if err := rows.Err(); err != nil {
		return "", fmt.Errorf("resolve onboarding milestone id rows: %w", err)
	}

	switch len(matches) {
	case 0:
		return "", fmt.Errorf("onboarding milestone id prefix %q not found", trimmedPrefix)
	case 1:
		return matches[0], nil
	default:
		return "", fmt.Errorf(
			"onboarding milestone id prefix %q is ambiguous: %s",
			trimmedPrefix,
			strings.Join(matches, ", "),
		)
	}
}

func (r *onboardingRepository) GetTemplateMilestone(
	ctx context.Context,
	milestoneID string,
) (*OnboardingTemplateMilestone, error) {
	row := r.conn.QueryRowContext(
		ctx,
		`SELECT id, template_id, title, COALESCE(description, ''), COALESCE(category, ''), days_from_start, sort_order
		 FROM onboarding_template_milestones
		 WHERE id = ?`,
		strings.TrimSpace(milestoneID),
	)
	milestone, err := scanOnboardingTemplateMilestone(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("onboarding milestone %q was not found", strings.TrimSpace(milestoneID))
		}
		return nil, fmt.Errorf("get onboarding milestone: %w", err)
	}
	return milestone, nil
}

func (r *onboardingRepository) CreatePlan(
	ctx context.Context,
	plan *OnboardingPlan,
	milestones []*OnboardingMilestone,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin create onboarding plan tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO onboarding_plans (id, person_id, template_id, status, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		plan.ID,
		plan.PersonID,
		nullableStr(plan.TemplateID),
		plan.Status,
		plan.CreatedAt.UTC().Format(sortableTimestampLayout),
	); err != nil {
		return fmt.Errorf("insert onboarding plan: %w", err)
	}

	for _, milestone := range milestones {
		var completedAt any
		if milestone.CompletedAt != nil {
			completedAt = milestone.CompletedAt.UTC().Format(sortableTimestampLayout)
		}
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO onboarding_milestones
			    (id, plan_id, title, description, category, expected_date, status, completed_at, sort_order)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			milestone.ID,
			plan.ID,
			milestone.Title,
			nullableStr(milestone.Description),
			nullableStr(milestone.Category),
			milestone.ExpectedDate,
			milestone.Status,
			completedAt,
			milestone.SortOrder,
		); err != nil {
			return fmt.Errorf("insert onboarding plan milestone: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit create onboarding plan tx: %w", err)
	}
	return nil
}

func (r *onboardingRepository) GetActivePlanByPerson(
	ctx context.Context,
	personID string,
) (*OnboardingPlan, error) {
	row := r.conn.QueryRowContext(
		ctx,
		`SELECT op.id, op.person_id, p.name, COALESCE(op.template_id, ''), COALESCE(ot.name, ''),
		        op.status, op.created_at
		 FROM onboarding_plans op
		 INNER JOIN persons p ON p.id = op.person_id
		 LEFT JOIN onboarding_templates ot ON ot.id = op.template_id
		 WHERE op.person_id = ? AND op.status = 'active'
		 ORDER BY op.created_at DESC, op.id DESC
		 LIMIT 1`,
		strings.TrimSpace(personID),
	)

	plan, err := scanOnboardingPlan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active onboarding plan: %w", err)
	}
	return plan, nil
}

func (r *onboardingRepository) GetLatestPlanByPerson(
	ctx context.Context,
	personID string,
) (*OnboardingPlan, error) {
	row := r.conn.QueryRowContext(
		ctx,
		`SELECT op.id, op.person_id, p.name, COALESCE(op.template_id, ''), COALESCE(ot.name, ''),
		        op.status, op.created_at
		 FROM onboarding_plans op
		 INNER JOIN persons p ON p.id = op.person_id
		 LEFT JOIN onboarding_templates ot ON ot.id = op.template_id
		 WHERE op.person_id = ?
		 ORDER BY op.created_at DESC, op.id DESC
		 LIMIT 1`,
		strings.TrimSpace(personID),
	)

	plan, err := scanOnboardingPlan(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get latest onboarding plan: %w", err)
	}
	return plan, nil
}

func (r *onboardingRepository) ListActivePlansByPeople(
	ctx context.Context,
	personIDs []string,
) (map[string]*OnboardingPlan, error) {
	trimmed := trimUniqueIDs(personIDs)
	if len(trimmed) == 0 {
		return map[string]*OnboardingPlan{}, nil
	}
	query, args := buildOnboardingInQuery(
		`SELECT op.id, op.person_id, p.name, COALESCE(op.template_id, ''), COALESCE(ot.name, ''),
		        op.status, op.created_at
		 FROM onboarding_plans op
		 INNER JOIN persons p ON p.id = op.person_id
		 LEFT JOIN onboarding_templates ot ON ot.id = op.template_id
		 WHERE op.status = 'active' AND op.person_id IN (%s)
		 ORDER BY op.person_id, op.created_at DESC, op.id DESC`,
		trimmed,
	)
	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list active onboarding plans by people: %w", err)
	}
	defer func() { _ = rows.Close() }()

	plans := make(map[string]*OnboardingPlan)
	for rows.Next() {
		plan, err := scanOnboardingPlan(rows)
		if err != nil {
			return nil, err
		}
		if _, ok := plans[plan.PersonID]; !ok {
			plans[plan.PersonID] = plan
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list active onboarding plans by people rows: %w", err)
	}
	return plans, nil
}

func (r *onboardingRepository) ListPlanMilestones(
	ctx context.Context,
	planID string,
) ([]*OnboardingMilestone, error) {
	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT id, plan_id, title, COALESCE(description, ''), COALESCE(category, ''),
		        expected_date, status, completed_at, sort_order
		 FROM onboarding_milestones
		 WHERE plan_id = ?
		 ORDER BY sort_order ASC, id ASC`,
		strings.TrimSpace(planID),
	)
	if err != nil {
		return nil, fmt.Errorf("list onboarding plan milestones: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var milestones []*OnboardingMilestone
	for rows.Next() {
		milestone, err := scanOnboardingMilestone(rows)
		if err != nil {
			return nil, err
		}
		milestones = append(milestones, milestone)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list onboarding plan milestones rows: %w", err)
	}
	linkedNoteIDs, err := r.listMilestoneLinkedNotes(ctx, planID)
	if err != nil {
		return nil, err
	}
	for _, milestone := range milestones {
		milestone.LinkedNoteIDs = linkedNoteIDs[milestone.ID]
	}
	return milestones, nil
}

func (r *onboardingRepository) ListPlanMilestonesByPlans(
	ctx context.Context,
	planIDs []string,
) (map[string][]*OnboardingMilestone, error) {
	trimmed := trimUniqueIDs(planIDs)
	if len(trimmed) == 0 {
		return map[string][]*OnboardingMilestone{}, nil
	}
	query, args := buildOnboardingInQuery(
		`SELECT id, plan_id, title, COALESCE(description, ''), COALESCE(category, ''),
		        expected_date, status, completed_at, sort_order
		 FROM onboarding_milestones
		 WHERE plan_id IN (%s)
		 ORDER BY plan_id, sort_order ASC, id ASC`,
		trimmed,
	)
	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list onboarding plan milestones by plans: %w", err)
	}
	defer func() { _ = rows.Close() }()

	milestonesByPlan := make(map[string][]*OnboardingMilestone)
	for rows.Next() {
		milestone, err := scanOnboardingMilestone(rows)
		if err != nil {
			return nil, err
		}
		milestonesByPlan[milestone.PlanID] = append(milestonesByPlan[milestone.PlanID], milestone)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list onboarding plan milestones by plans rows: %w", err)
	}
	linkedNoteIDs, err := r.listMilestoneLinkedNotesByPlans(ctx, trimmed)
	if err != nil {
		return nil, err
	}
	for planID, milestones := range milestonesByPlan {
		for _, milestone := range milestones {
			milestone.LinkedNoteIDs = linkedNoteIDs[milestone.ID]
		}
		milestonesByPlan[planID] = milestones
	}
	return milestonesByPlan, nil
}

func (r *onboardingRepository) CompletePlanMilestone(
	ctx context.Context,
	planID string,
	milestoneID string,
	completedAt time.Time,
	noteIDs []string,
	completePlan bool,
) error {
	tx, err := r.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin complete onboarding milestone tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE onboarding_milestones
		 SET status = 'completed', completed_at = ?
		 WHERE id = ? AND plan_id = ?`,
		completedAt.UTC().Format(sortableTimestampLayout),
		milestoneID,
		planID,
	); err != nil {
		return fmt.Errorf("update onboarding milestone completion: %w", err)
	}
	if _, err := tx.ExecContext(
		ctx,
		`DELETE FROM note_milestones WHERE milestone_id = ?`,
		milestoneID,
	); err != nil {
		return fmt.Errorf("clear onboarding milestone note links: %w", err)
	}
	for _, noteID := range noteIDs {
		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO note_milestones (note_id, milestone_id) VALUES (?, ?)`,
			noteID,
			milestoneID,
		); err != nil {
			return fmt.Errorf("link note to onboarding milestone: %w", err)
		}
	}
	if completePlan {
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE onboarding_plans SET status = 'completed' WHERE id = ?`,
			planID,
		); err != nil {
			return fmt.Errorf("complete onboarding plan: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit complete onboarding milestone tx: %w", err)
	}
	return nil
}

func (r *onboardingRepository) listMilestoneLinkedNotes(
	ctx context.Context,
	planID string,
) (map[string][]string, error) {
	rows, err := r.conn.QueryContext(
		ctx,
		`SELECT nm.milestone_id, nm.note_id
		 FROM note_milestones nm
		 INNER JOIN onboarding_milestones om ON om.id = nm.milestone_id
		 WHERE om.plan_id = ?
		 ORDER BY om.sort_order ASC, nm.rowid ASC`,
		strings.TrimSpace(planID),
	)
	if err != nil {
		return nil, fmt.Errorf("list onboarding milestone note links: %w", err)
	}
	defer func() { _ = rows.Close() }()

	linked := make(map[string][]string)
	for rows.Next() {
		var milestoneID string
		var noteID string
		if err := rows.Scan(&milestoneID, &noteID); err != nil {
			return nil, fmt.Errorf("scan onboarding milestone note link: %w", err)
		}
		linked[milestoneID] = append(linked[milestoneID], noteID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list onboarding milestone note link rows: %w", err)
	}
	return linked, nil
}

func (r *onboardingRepository) listMilestoneLinkedNotesByPlans(
	ctx context.Context,
	planIDs []string,
) (map[string][]string, error) {
	trimmed := trimUniqueIDs(planIDs)
	if len(trimmed) == 0 {
		return map[string][]string{}, nil
	}
	query, args := buildOnboardingInQuery(
		`SELECT nm.milestone_id, nm.note_id
		 FROM note_milestones nm
		 INNER JOIN onboarding_milestones om ON om.id = nm.milestone_id
		 WHERE om.plan_id IN (%s)
		 ORDER BY om.plan_id, om.sort_order ASC, nm.rowid ASC`,
		trimmed,
	)
	rows, err := r.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list onboarding milestone note links by plans: %w", err)
	}
	defer func() { _ = rows.Close() }()

	linked := make(map[string][]string)
	for rows.Next() {
		var milestoneID string
		var noteID string
		if err := rows.Scan(&milestoneID, &noteID); err != nil {
			return nil, fmt.Errorf("scan onboarding milestone note link: %w", err)
		}
		linked[milestoneID] = append(linked[milestoneID], noteID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list onboarding milestone note link rows: %w", err)
	}
	return linked, nil
}

func scanOnboardingTemplate(scanner interface {
	Scan(dest ...any) error
}) (*OnboardingTemplate, error) {
	tmpl := &OnboardingTemplate{}
	var createdAt string
	if err := scanner.Scan(
		&tmpl.ID,
		&tmpl.Name,
		&tmpl.Description,
		&createdAt,
		&tmpl.MilestoneCount,
	); err != nil {
		return nil, err
	}
	parsed, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse onboarding_templates.created_at: %w", err)
	}
	tmpl.CreatedAt = parsed
	tmpl.IsBuiltin = isBuiltinOnboardingTemplateName(tmpl.Name)
	return tmpl, nil
}

func scanOnboardingTemplateMilestone(scanner interface {
	Scan(dest ...any) error
}) (*OnboardingTemplateMilestone, error) {
	milestone := &OnboardingTemplateMilestone{}
	if err := scanner.Scan(
		&milestone.ID,
		&milestone.TemplateID,
		&milestone.Title,
		&milestone.Description,
		&milestone.Category,
		&milestone.DaysFromStart,
		&milestone.SortOrder,
	); err != nil {
		return nil, fmt.Errorf("scan onboarding milestone: %w", err)
	}
	return milestone, nil
}

func scanOnboardingPlan(scanner interface {
	Scan(dest ...any) error
}) (*OnboardingPlan, error) {
	plan := &OnboardingPlan{}
	var createdAt string
	if err := scanner.Scan(
		&plan.ID,
		&plan.PersonID,
		&plan.PersonName,
		&plan.TemplateID,
		&plan.TemplateName,
		&plan.Status,
		&createdAt,
	); err != nil {
		return nil, err
	}
	parsed, err := time.Parse(sortableTimestampLayout, createdAt)
	if err != nil {
		return nil, fmt.Errorf("parse onboarding_plans.created_at: %w", err)
	}
	plan.CreatedAt = parsed
	return plan, nil
}

func scanOnboardingMilestone(scanner interface {
	Scan(dest ...any) error
}) (*OnboardingMilestone, error) {
	milestone := &OnboardingMilestone{}
	var completedAt *string
	if err := scanner.Scan(
		&milestone.ID,
		&milestone.PlanID,
		&milestone.Title,
		&milestone.Description,
		&milestone.Category,
		&milestone.ExpectedDate,
		&milestone.Status,
		&completedAt,
		&milestone.SortOrder,
	); err != nil {
		return nil, fmt.Errorf("scan onboarding plan milestone: %w", err)
	}
	if completedAt != nil {
		parsed, err := time.Parse(sortableTimestampLayout, *completedAt)
		if err != nil {
			return nil, fmt.Errorf("parse onboarding_milestones.completed_at: %w", err)
		}
		milestone.CompletedAt = &parsed
	}
	return milestone, nil
}

func isBuiltinOnboardingTemplateName(name string) bool {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "new-grad", "experienced-hire":
		return true
	default:
		return false
	}
}

func trimUniqueIDs(values []string) []string {
	out := make([]string, 0, len(values))
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			continue
		}
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	return out
}

func buildOnboardingInQuery(base string, ids []string) (string, []any) {
	placeholders := make([]string, 0, len(ids))
	args := make([]any, 0, len(ids))
	for _, id := range ids {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	return fmt.Sprintf(base, strings.Join(placeholders, ", ")), args
}
