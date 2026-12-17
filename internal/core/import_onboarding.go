package core

import (
	"context"
	"fmt"

	"github.com/mbell-nzl/whet/internal/db"
)

func (s *ImportService) importOnboardingRows(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	if err := s.importOnboardingTemplates(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	if err := s.importOnboardingPlans(ctx, repo, data, mode, summary, st, dryRun); err != nil {
		return err
	}
	return s.importNoteMilestoneLinks(ctx, repo, data, mode, summary, st, dryRun)
}

func (s *ImportService) importOnboardingTemplates(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.OnboardingTemplates {
		if row.IsBuiltin {
			summary.warn("onboarding_templates", row.ID, "built-in rows are skipped")
			continue
		}
		result, err := repo.ImportOnboardingTemplate(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import onboarding_templates: %w", err)
		}
		applyImportResult(summary, "onboarding_templates", result)
		st.otpls[row.ID] = struct{}{}
	}
	for _, row := range data.OnboardingTemplateMilestones {
		templateOK, err := st.hasOnboardingTemplate(ctx, repo, row.TemplateID)
		if err != nil {
			return fmt.Errorf("import onboarding_template_milestones: %w", err)
		}
		if !templateOK {
			summary.warn("onboarding_template_milestones", row.ID, "missing template "+row.TemplateID)
			continue
		}
		result, err := repo.ImportOnboardingTemplateMilestone(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import onboarding_template_milestones: %w", err)
		}
		applyImportResult(summary, "onboarding_template_milestones", result)
	}
	return nil
}

func (s *ImportService) importOnboardingPlans(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.OnboardingPlans {
		personID, ok, err := st.resolvePerson(ctx, repo, row.PersonID)
		if err != nil {
			return fmt.Errorf("import onboarding_plans: %w", err)
		}
		templateOK := true
		if row.TemplateID != nil {
			templateOK, err = st.hasOnboardingTemplate(ctx, repo, *row.TemplateID)
			if err != nil {
				return fmt.Errorf("import onboarding_plans: %w", err)
			}
		}
		if !ok || !templateOK {
			summary.warn("onboarding_plans", row.ID, "missing parent")
			continue
		}
		result, err := repo.ImportOnboardingPlan(ctx, row, personID, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import onboarding_plans: %w", err)
		}
		applyImportResult(summary, "onboarding_plans", result)
		st.plans[row.ID] = struct{}{}
	}
	for _, row := range data.OnboardingPlanMilestones {
		planOK, err := st.hasOnboardingPlan(ctx, repo, row.PlanID)
		if err != nil {
			return fmt.Errorf("import onboarding_plan_milestones: %w", err)
		}
		if !planOK {
			summary.warn("onboarding_plan_milestones", row.ID, "missing plan "+row.PlanID)
			continue
		}
		result, err := repo.ImportOnboardingPlanMilestone(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import onboarding_plan_milestones: %w", err)
		}
		applyImportResult(summary, "onboarding_plan_milestones", result)
	}
	return nil
}

func (s *ImportService) importNoteMilestoneLinks(
	ctx context.Context, repo db.ImportRepository, data *FullExportData, mode ImportConflictMode,
	summary *ImportSummary, st *importState, dryRun bool,
) error {
	for _, row := range data.NoteMilestones {
		milestoneExists, err := repo.OnboardingMilestoneExists(ctx, row.MilestoneID)
		if err != nil {
			return fmt.Errorf("import note_milestones: lookup milestone %s: %w", row.MilestoneID, err)
		}
		if !st.hasNote(row.NoteID) || !milestoneExists {
			summary.bump("note_milestones", "skipped")
			continue
		}
		result, err := repo.ImportNoteMilestone(ctx, row, mode == ImportConflictOverwrite, dryRun)
		if err != nil {
			return fmt.Errorf("import note_milestones: %w", err)
		}
		applyImportResult(summary, "note_milestones", result)
	}
	return nil
}
