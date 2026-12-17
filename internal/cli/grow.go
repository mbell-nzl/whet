package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/spf13/cobra"
)

func newGrowCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "grow <person>",
		Short: "Build a read-only GROW coaching view",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			doc, dimMap, err := loadGrowDocument(cmd, app, args[0])
			if err != nil {
				return err
			}
			if app.JSONOutput {
				return writeGrowJSON(cmd, doc, dimMap)
			}
			return writeGrowHuman(cmd, doc, dimMap)
		}),
	}
}

func loadGrowDocument(
	cmd *cobra.Command,
	app *App,
	personRef string,
) (*core.GrowDocument, map[string]*db.GrowthDimension, error) {
	doc, err := newGrowService(app).BuildDocument(cmd.Context(), personRef)
	if err != nil {
		return nil, nil, renderPersonLifecycleError(cmd, err)
	}
	dims, err := newGrowthService(app).ListDimensions(cmd.Context())
	if err != nil {
		return nil, nil, renderError(cmd, err)
	}
	return doc, buildDimMap(dims), nil
}

func newGrowService(app *App) *core.GrowService {
	personRepo := db.NewPersonRepository(app.DB)
	return core.NewGrowService(
		personRepo,
		db.NewTemplateRepository(app.DB),
		db.NewGoalRepository(app.DB),
		db.NewActionRepository(app.DB),
		db.NewInitiativeRepository(app.DB),
		newGrowthService(app),
		db.NewNoteRepository(app.DB),
		core.NewOnboardingService(personRepo, db.NewOnboardingRepository(app.DB), db.NewNoteRepository(app.DB)),
	)
}

func writeGrowHuman(
	cmd *cobra.Command,
	doc *core.GrowDocument,
	dimMap map[string]*db.GrowthDimension,
) error {
	renderer := rendererForCommand(cmd)
	now := time.Now()
	header := renderer.Colorize("header", "GROW Coaching View: ") + formatPersonName(renderer, doc.Person.Name)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), header); err != nil {
		return err
	}
	for _, section := range doc.Sections {
		if err := writeGrowSectionHuman(cmd, doc.Person.Name, section, dimMap, now); err != nil {
			return err
		}
	}
	return nil
}

func writeGrowSectionHuman(
	cmd *cobra.Command,
	personName string,
	section core.GrowSection,
	dimMap map[string]*db.GrowthDimension,
	now time.Time,
) error {
	renderer := rendererForCommand(cmd)
	header := renderer.Colorize("header", growSectionHeader(section))
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "\n%s\n\n", header); err != nil {
		return err
	}
	if err := writeGrowPromptsHuman(cmd, renderer, section.Prompt, personName); err != nil {
		return err
	}
	if section.Goal != nil {
		if err := writeGrowSubBlockSeparator(cmd); err != nil {
			return err
		}
		return writeGrowGoalSectionHuman(cmd, personName, section.Goal, dimMap, now)
	}
	if section.Reality != nil {
		if err := writeGrowSubBlockSeparator(cmd); err != nil {
			return err
		}
		return writeGrowRealitySectionHuman(cmd, personName, section.Reality, now)
	}
	if section.Will != nil {
		if err := writeGrowSubBlockSeparator(cmd); err != nil {
			return err
		}
		return writeGrowWillSectionHuman(cmd, personName, section.Will, now)
	}
	return nil
}

func growSectionHeader(section core.GrowSection) string {
	if section.Key != "" {
		return strings.ToUpper(string(section.Key))
	}
	return strings.ToUpper(strings.TrimSpace(section.Title))
}

func writeGrowGoalSectionHuman(
	cmd *cobra.Command,
	personName string,
	section *core.GrowGoalSection,
	dimMap map[string]*db.GrowthDimension,
	now time.Time,
) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Goals:"); err != nil {
		return err
	}
	if len(section.Goals) == 0 {
		if err := renderActionableHint(
			cmd,
			"No active goals. Add one: ",
			fmt.Sprintf("whet goal add %s --title \"...\"", quoteHintArg(personName)),
		); err != nil {
			return err
		}
	} else if err := writeGoalEntriesHumanWithRenderer(cmd, section.Goals, renderer, now); err != nil {
		return err
	}
	if err := writeGrowSubBlockSeparator(cmd); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Growth Assessments:"); err != nil {
		return err
	}
	if len(section.GrowthAssessments) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No growth assessments for ", personName, ". Record one: "),
			fmt.Sprintf("whet growth assess %s --dimension ... --rating ...", quoteHintArg(personName)),
		)
	}
	for _, assessment := range section.GrowthAssessments {
		date := renderer.FormatDate(assessment.AssessedAt.UTC())
		if _, err := fmt.Fprintln(
			cmd.OutOrStdout(),
			formatGrowthAssessmentLine(assessment, dimMap, renderer, date),
		); err != nil {
			return err
		}
	}
	return nil
}

func writeGrowRealitySectionHuman(
	cmd *cobra.Command,
	personName string,
	section *core.GrowRealitySection,
	now time.Time,
) error {
	if err := writeGrowNotesHuman(cmd, personName, section.RecentNotes); err != nil {
		return err
	}
	if err := writeGrowSubBlockSeparator(cmd); err != nil {
		return err
	}
	return writeGrowInitiativesHuman(cmd, personName, section.Initiatives)
}

func writeGrowNotesHuman(cmd *cobra.Command, personName string, notes []*core.NoteRecordView) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Recent Notes (last 30 days):"); err != nil {
		return err
	}
	if len(notes) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No recent notes for ", personName, ". Add one: "),
			fmt.Sprintf("whet note %s \"...\"", quoteHintArg(personName)),
		)
	}
	for _, line := range prepNoteLines(notes, renderer) {
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func writeGrowInitiativesHuman(cmd *cobra.Command, personName string, initiatives []*core.InitiativeRecordView) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Active Initiatives:"); err != nil {
		return err
	}
	if len(initiatives) == 0 {
		return renderActionableHint(
			cmd,
			"No active initiatives. Create one: ",
			fmt.Sprintf("whet initiative add --title \"...\" --person %s", quoteHintArg(personName)),
		)
	}
	for _, initiative := range initiatives {
		short := renderer.Colorize("label", "["+shortID(initiative.ID)+"]")
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "- %s  %s\n", initiative.Title, short); err != nil {
			return err
		}
	}
	return nil
}

func writeGrowOnboardingHuman(cmd *cobra.Command, personName string, progress *core.OnboardingProgressView) error {
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), "Onboarding Progress:"); err != nil {
		return err
	}
	if progress == nil {
		return renderActionableHint(
			cmd,
			"No onboarding plan. Start one: ",
			fmt.Sprintf("whet onboarding assign %s --template ...", quoteHintArg(personName)),
		)
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Template: %s\n", progress.TemplateName); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "Completed: %d\nPending: %d\n",
		progress.CompletedMilestones, progress.PendingMilestones); err != nil {
		return err
	}
	if err := writeGrowMilestoneBucket(cmd, "Overdue", progress.Overdue); err != nil {
		return err
	}
	if err := writeGrowMilestoneBucket(cmd, "Current", progress.Current); err != nil {
		return err
	}
	return writeGrowMilestoneBucket(cmd, "Upcoming", progress.Upcoming)
}

func writeGrowMilestoneBucket(cmd *cobra.Command, title string, milestones []*core.OnboardingMilestoneView) error {
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s:\n", title); err != nil {
		return err
	}
	if len(milestones) == 0 {
		_, err := fmt.Fprintf(cmd.OutOrStdout(), "- No %s milestones.\n", strings.ToLower(title))
		return err
	}
	for _, milestone := range milestones {
		renderer := rendererForCommand(cmd)
		expectedDate := formatPrepDate(milestone.ExpectedDate, renderer)
		if _, err := fmt.Fprintf(cmd.OutOrStdout(), "- %s (%s)\n", milestone.Title, expectedDate); err != nil {
			return err
		}
	}
	return nil
}

func writeGrowJSON(
	cmd *cobra.Command,
	doc *core.GrowDocument,
	dimMap map[string]*db.GrowthDimension,
) error {
	sections := make([]map[string]any, 0, len(doc.Sections))
	for _, section := range doc.Sections {
		item := map[string]any{
			"key":    string(section.Key),
			"title":  section.Title,
			"prompt": section.Prompt,
		}
		if section.Goal != nil {
			item["goals"] = growGoalsToMaps(section.Goal.Goals)
			item["growth_assessments"] = growAssessmentsToMaps(section.Goal.GrowthAssessments, dimMap)
		}
		if section.Reality != nil {
			item["recent_notes"] = growNotesToMaps(section.Reality.RecentNotes)
			item["initiatives"] = growInitiativesToMaps(section.Reality.Initiatives)
			item["overdue_actions"] = growActionsToMaps(section.Reality.OverdueActions)
			item["onboarding"] = onboardingProgressToMap(section.Reality.Onboarding)
		}
		sections = append(sections, item)
	}
	return writeJSON(cmd, map[string]any{
		"person_id":   doc.Person.ID,
		"person_name": doc.Person.Name,
		"sections":    sections,
	})
}

func growGoalsToMaps(goals []core.GoalEntry) []map[string]any {
	out := make([]map[string]any, 0, len(goals))
	for _, goal := range goals {
		out = append(out, goalToMap(goal.Goal, goal.DueState))
	}
	return out
}

func growAssessmentsToMaps(
	assessments []*core.GrowthAssessmentView,
	dimMap map[string]*db.GrowthDimension,
) []map[string]any {
	out := make([]map[string]any, 0, len(assessments))
	for _, assessment := range assessments {
		out = append(out, assessmentViewToMap(assessment, dimMap))
	}
	return out
}

func growNotesToMaps(notes []*core.NoteRecordView) []map[string]any {
	out := make([]map[string]any, 0, len(notes))
	for _, note := range notes {
		out = append(out, noteToMap(note, ""))
	}
	return out
}

func growInitiativesToMaps(initiatives []*core.InitiativeRecordView) []map[string]any {
	out := make([]map[string]any, 0, len(initiatives))
	for _, initiative := range initiatives {
		out = append(out, initiativeToMap(initiative))
	}
	return out
}

func growActionsToMaps(actions []core.ActionEntry) []map[string]any {
	out := make([]map[string]any, 0, len(actions))
	for _, action := range actions {
		out = append(out, actionToMap(action.Action, action.Urgency))
	}
	return out
}

func onboardingProgressToMap(progress *core.OnboardingProgressView) any {
	if progress == nil {
		return nil
	}
	return map[string]any{
		"template_name":        progress.TemplateName,
		"completed_milestones": progress.CompletedMilestones,
		"pending_milestones":   progress.PendingMilestones,
		"overdue":              growMilestonesToMaps(progress.Overdue),
		"current":              growMilestonesToMaps(progress.Current),
		"upcoming":             growMilestonesToMaps(progress.Upcoming),
	}
}

func growMilestonesToMaps(milestones []*core.OnboardingMilestoneView) []map[string]any {
	out := make([]map[string]any, 0, len(milestones))
	for _, milestone := range milestones {
		out = append(out, map[string]any{
			"id":            milestone.ID,
			"title":         milestone.Title,
			"expected_date": milestone.ExpectedDate,
			"status":        milestone.Status,
		})
	}
	return out
}
