// Package db provides SQLite connection management and migration runner.
package db

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Seed populates the database with default meeting templates, growth dimensions,
// and onboarding templates. It is idempotent: existing rows (matched by unique name)
// are left unchanged.
func Seed(conn *sql.DB) error {
	if err := SeedMeetingTemplates(conn); err != nil {
		return fmt.Errorf("seed meeting templates: %w", err)
	}
	if err := SeedGrowthDimensions(conn); err != nil {
		return fmt.Errorf("seed growth dimensions: %w", err)
	}
	if err := SeedOnboardingTemplates(conn); err != nil {
		return fmt.Errorf("seed onboarding templates: %w", err)
	}
	return nil
}

// templateSection represents one section within a meeting template.
type templateSection struct {
	name        string
	description string
}

// meetingTemplateData holds a template definition with its sections.
type meetingTemplateData struct {
	name     string
	sections []templateSection
}

// SeedMeetingTemplates inserts the 5 built-in meeting templates and their sections.
// Uses INSERT OR IGNORE for idempotency.
func SeedMeetingTemplates(conn *sql.DB) error {
	templates := builtinMeetingTemplates()
	now := time.Now().UTC().Format(time.RFC3339)

	for _, tmpl := range templates {
		tmplID := uuid.New().String()
		_, err := conn.Exec(`
			INSERT OR IGNORE INTO meeting_templates (id, name, is_builtin, created_at, updated_at)
			VALUES (?, ?, 1, ?, ?)`,
			tmplID, tmpl.name, now, now,
		)
		if err != nil {
			return fmt.Errorf("insert template %q: %w", tmpl.name, err)
		}

		// Resolve the actual ID (may differ from tmplID if row already existed)
		var actualID string
		row := conn.QueryRow("SELECT id FROM meeting_templates WHERE name = ?", tmpl.name)
		if err := row.Scan(&actualID); err != nil {
			return fmt.Errorf("resolve template id for %q: %w", tmpl.name, err)
		}

		if err := insertTemplateSections(conn, actualID, tmpl.sections); err != nil {
			return fmt.Errorf("insert sections for template %q: %w", tmpl.name, err)
		}
	}
	return nil
}

// insertTemplateSections inserts sections for a template only if none exist yet.
// Since meeting_template_sections has no unique constraint on (template_id, name),
// we skip insertion entirely if any sections already exist for this template.
func insertTemplateSections(conn *sql.DB, templateID string, sections []templateSection) error {
	var count int
	row := conn.QueryRow(
		"SELECT COUNT(*) FROM meeting_template_sections WHERE template_id = ?",
		templateID,
	)
	if err := row.Scan(&count); err != nil {
		return fmt.Errorf("check existing sections: %w", err)
	}
	if count > 0 {
		return nil
	}

	for i, section := range sections {
		sectionID := uuid.New().String()
		_, err := conn.Exec(`
			INSERT INTO meeting_template_sections
			    (id, template_id, name, description, sort_order)
			VALUES (?, ?, ?, ?, ?)`,
			sectionID, templateID, section.name, nullableString(section.description), i+1,
		)
		if err != nil {
			return fmt.Errorf("insert section %q: %w", section.name, err)
		}
	}
	return nil
}

// nullableString returns nil for empty strings, otherwise the string value.
// This stores empty descriptions as NULL rather than empty string.
func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// SeedGrowthDimensions inserts the 5 default growth dimensions with labels.
// Uses INSERT OR IGNORE for idempotency.
func SeedGrowthDimensions(conn *sql.DB) error {
	dimensions := []string{
		"Technical Depth",
		"Communication",
		"Ownership & Delivery",
		"Collaboration",
		"Leadership & Influence",
	}
	labels := []struct {
		level int
		label string
	}{
		{1, "Developing"},
		{2, "Building"},
		{3, "Proficient"},
		{4, "Advanced"},
		{5, "Leading"},
	}
	now := time.Now().UTC().Format(time.RFC3339)

	for i, name := range dimensions {
		dimID := uuid.New().String()
		_, err := conn.Exec(`
			INSERT OR IGNORE INTO growth_dimensions
			    (id, name, scale_min, scale_max, sort_order, created_at)
			VALUES (?, ?, 1, 5, ?, ?)`,
			dimID, name, i+1, now,
		)
		if err != nil {
			return fmt.Errorf("insert growth dimension %q: %w", name, err)
		}

		var actualID string
		row := conn.QueryRow("SELECT id FROM growth_dimensions WHERE name = ?", name)
		if err := row.Scan(&actualID); err != nil {
			return fmt.Errorf("resolve dimension id for %q: %w", name, err)
		}

		for _, lbl := range labels {
			_, err := conn.Exec(`
				INSERT OR IGNORE INTO growth_dimension_labels (dimension_id, level, label)
				VALUES (?, ?, ?)`,
				actualID, lbl.level, lbl.label,
			)
			if err != nil {
				return fmt.Errorf("insert label level %d for %q: %w", lbl.level, name, err)
			}
		}
	}
	return nil
}

// onboardingMilestone represents a single milestone in an onboarding template.
type onboardingMilestone struct {
	title    string
	category string
	days     int
}

// SeedOnboardingTemplates inserts the 2 default onboarding templates with milestones.
// Uses INSERT OR IGNORE for idempotency.
func SeedOnboardingTemplates(conn *sql.DB) error {
	milestones := defaultOnboardingMilestones()
	now := time.Now().UTC().Format(time.RFC3339)
	templates := []struct {
		name        string
		description string
	}{
		{"new-grad", "For new graduates and early-career hires"},
		{"experienced-hire", "For mid-to-senior experienced hires"},
	}

	for _, tmpl := range templates {
		tmplID := uuid.New().String()
		_, err := conn.Exec(`
			INSERT OR IGNORE INTO onboarding_templates (id, name, description, created_at)
			VALUES (?, ?, ?, ?)`,
			tmplID, tmpl.name, tmpl.description, now,
		)
		if err != nil {
			return fmt.Errorf("insert onboarding template %q: %w", tmpl.name, err)
		}

		var actualID string
		row := conn.QueryRow("SELECT id FROM onboarding_templates WHERE name = ?", tmpl.name)
		if err := row.Scan(&actualID); err != nil {
			return fmt.Errorf("resolve onboarding template id for %q: %w", tmpl.name, err)
		}

		if err := insertOnboardingMilestones(conn, actualID, milestones); err != nil {
			return fmt.Errorf("insert milestones for %q: %w", tmpl.name, err)
		}
	}
	return nil
}

// insertOnboardingMilestones inserts milestones for an onboarding template only if
// none exist yet. Since onboarding_template_milestones has no unique constraint on
// (template_id, title), we skip insertion if milestones already exist.
func insertOnboardingMilestones(conn *sql.DB, templateID string, milestones []onboardingMilestone) error {
	var count int
	row := conn.QueryRow(
		"SELECT COUNT(*) FROM onboarding_template_milestones WHERE template_id = ?",
		templateID,
	)
	if err := row.Scan(&count); err != nil {
		return fmt.Errorf("check existing milestones: %w", err)
	}
	if count > 0 {
		return nil
	}

	for i, m := range milestones {
		milestoneID := uuid.New().String()
		_, err := conn.Exec(`
			INSERT INTO onboarding_template_milestones
			    (id, template_id, title, category, days_from_start, sort_order)
			VALUES (?, ?, ?, ?, ?, ?)`,
			milestoneID, templateID, m.title, m.category, m.days, i+1,
		)
		if err != nil {
			return fmt.Errorf("insert milestone %q: %w", m.title, err)
		}
	}
	return nil
}

// defaultOnboardingMilestones returns the canonical milestone set per TRD-SEED-003.
func defaultOnboardingMilestones() []onboardingMilestone {
	return []onboardingMilestone{
		{"Meet all immediate team members", "Relationships", 5},
		{"Development environment fully set up", "Technical", 5},
		{"Complete first code review", "Technical", 10},
		{"Understand team's current sprint/priorities", "Process", 7},
		{"Meet key cross-functional stakeholders", "Relationships", 14},
		{"First small contribution merged", "Technical", 14},
		{"Understand deployment pipeline and on-call", "Process", 21},
		{"Present work to team (demo or tech talk)", "Technical", 30},
		{"Independently deliver a medium-scoped task", "Technical", 45},
		{"Own a feature or workstream end-to-end", "Technical", 60},
		{"Contribute to roadmap or technical planning", "Process", 75},
		{"Comfortable operating independently in role", "Technical", 90},
	}
}

// builtinMeetingTemplates returns the 5 built-in meeting templates per TRD-SEED-001.
func builtinMeetingTemplates() []meetingTemplateData {
	return []meetingTemplateData{
		{
			name: "default",
			sections: []templateSection{
				{name: "Catch-up / Personal"},
				{name: "Their Topics"},
				{name: "My Topics"},
				{name: "Growth & Development"},
				{name: "Action Items"},
			},
		},
		careerTemplate(),
		first11Template(),
		{
			name: "performance",
			sections: []templateSection{
				{name: "Strengths & Recent Wins"},
				{name: "Areas for Improvement"},
				{name: "Feedback (Situation / Behaviour / Impact)"},
				{name: "Expectations Going Forward"},
				{name: "Support Needed"},
				{name: "Action Items"},
			},
		},
		{
			name: "upward",
			sections: []templateSection{
				{name: "Updates \u2014 What do they need to know?"},
				{name: "Asks \u2014 What do I need from them?"},
				{name: "Blockers \u2014 What's in my way that they can help with?"},
				{name: "Feedback Upward \u2014 Things I want to flag"},
				{name: "Career & Growth \u2014 My development, my goals, my trajectory"},
				{name: "Their Topics"},
				{name: "Action Items"},
			},
		},
	}
}
