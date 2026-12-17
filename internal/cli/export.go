package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	md "github.com/mbell-nzl/whet/internal/markdown"
	"github.com/spf13/cobra"
)

type exportFlags struct {
	format   string
	output   string
	handover bool
	review   bool
	all      bool
}

func newExportCmd(app *App) *cobra.Command {
	var flags exportFlags

	cmd := &cobra.Command{
		Use:   "export [person]",
		Short: "Export a person packet or a full JSON backup",
		Args:  cobra.ArbitraryArgs,
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if err := validateExportArgs(cmd, args, flags); err != nil {
				return renderError(cmd, err)
			}
			if flags.all {
				output, err := runFullExport(cmd, app)
				if err != nil {
					return renderError(cmd, err)
				}
				if err := writeExportOutput(cmd, output, flags.output); err != nil {
					return renderError(cmd, err)
				}
				return nil
			}
			if err := validateExportFormat(flags.format); err != nil {
				return renderError(cmd, err)
			}
			if err := validateExportSelection(flags); err != nil {
				return renderError(cmd, err)
			}

			output, err := runPersonExport(cmd, app, flags, args[0])
			if err != nil {
				return err
			}
			if err := writeExportOutput(cmd, output, flags.output); err != nil {
				return renderError(cmd, err)
			}
			return nil
		}),
	}

	cmd.Flags().StringVar(&flags.format, "format", "md", "Export format (md)")
	cmd.Flags().StringVar(&flags.output, "output", "", "Write output to a file instead of stdout")
	cmd.Flags().BoolVar(&flags.handover, "handover", false, "Render the manager handover export")
	cmd.Flags().BoolVar(&flags.review, "review", false, "Render the review-preparation export")
	cmd.Flags().BoolVar(&flags.all, "all", false, "Export a full JSON backup of all data")
	return cmd
}

func validateExportArgs(cmd *cobra.Command, args []string, flags exportFlags) error {
	if flags.all {
		switch {
		case len(args) > 0:
			return fmt.Errorf("--all cannot be used with a person argument")
		case flags.handover || flags.review:
			return fmt.Errorf("--all cannot be combined with --handover or --review")
		case cmd.Flags().Changed("format"):
			return fmt.Errorf("--all always exports JSON; omit --format")
		default:
			return nil
		}
	}
	return cobra.ExactArgs(1)(cmd, args)
}

func validateExportFormat(format string) error {
	if strings.EqualFold(strings.TrimSpace(format), "md") {
		return nil
	}
	return fmt.Errorf("invalid --format %q: only md is supported", format)
}

func validateExportSelection(flags exportFlags) error {
	if flags.handover && flags.review {
		return fmt.Errorf("choose one export format: --handover or --review")
	}
	return nil
}

func newExportService(app *App) *core.ExportService {
	personRepo := db.NewPersonRepository(app.DB)
	return core.NewExportService(
		personRepo,
		db.NewContextRepository(app.DB),
		db.NewGrowthRepository(app.DB),
		db.NewGoalRepository(app.DB),
		db.NewInitiativeRepository(app.DB),
		db.NewOnboardingRepository(app.DB),
		db.NewNoteRepository(app.DB),
	)
}

func newExportAllService(app *App) *core.ExportAllService {
	return core.NewExportAllService(db.NewExportRepository(app.DB))
}

func runPersonExport(cmd *cobra.Command, app *App, flags exportFlags, personRef string) (string, error) {
	service := newExportService(app)
	switch {
	case flags.handover:
		data, err := service.GetHandoverData(cmd.Context(), personRef, time.Now().UTC())
		if err != nil {
			return "", renderPersonLifecycleError(cmd, err)
		}
		return renderHandoverExport(app, data)
	case flags.review:
		data, err := service.GetReviewData(cmd.Context(), personRef)
		if err != nil {
			return "", renderPersonLifecycleError(cmd, err)
		}
		return renderReviewExport(app, data)
	default:
		data, err := service.GetProfileData(cmd.Context(), personRef, time.Now().UTC())
		if err != nil {
			return "", renderPersonLifecycleError(cmd, err)
		}
		return renderProfileExport(app, data)
	}
}

func runFullExport(cmd *cobra.Command, app *App) (string, error) {
	data, err := newExportAllService(app).ExportAll(cmd.Context())
	if err != nil {
		return "", err
	}
	raw, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", fmt.Errorf("render full export json: %w", err)
	}
	return string(raw) + "\n", nil
}

func renderProfileExport(app *App, data *core.PersonExportData) (string, error) {
	if app.JSONOutput {
		payload := profileExportToMap(data)
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return "", fmt.Errorf("render profile json: %w", err)
		}
		return string(raw) + "\n", nil
	}

	output, err := md.RenderProfile(data, md.ProfileRenderOptions{DateFormat: app.Cfg.DateFormat})
	if err != nil {
		return "", err
	}
	return output, nil
}

func renderHandoverExport(app *App, data *core.HandoverExportData) (string, error) {
	if app.JSONOutput {
		raw, err := json.MarshalIndent(handoverExportToMap(data), "", "  ")
		if err != nil {
			return "", fmt.Errorf("render handover json: %w", err)
		}
		return string(raw) + "\n", nil
	}
	output, err := md.RenderHandover(data, md.ProfileRenderOptions{DateFormat: app.Cfg.DateFormat})
	if err != nil {
		return "", err
	}
	return output, nil
}

func renderReviewExport(app *App, data *core.ReviewExportData) (string, error) {
	if app.JSONOutput {
		raw, err := json.MarshalIndent(reviewExportToMap(data), "", "  ")
		if err != nil {
			return "", fmt.Errorf("render review json: %w", err)
		}
		return string(raw) + "\n", nil
	}
	output, err := md.RenderReview(data, md.ProfileRenderOptions{DateFormat: app.Cfg.DateFormat})
	if err != nil {
		return "", err
	}
	return output, nil
}

func writeExportOutput(cmd *cobra.Command, content string, outputPath string) error {
	if strings.TrimSpace(outputPath) == "" {
		_, err := fmt.Fprint(cmd.OutOrStdout(), content)
		return err
	}
	if err := os.WriteFile(outputPath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write export file: %w", err)
	}
	return nil
}

func profileExportToMap(data *core.PersonExportData) map[string]any {
	out := personToMap(data.Person)
	out["personal_context"] = personalContextToMap(data.PersonalContext)
	out["growth_assessments"] = growthAssessmentsToMaps(data.GrowthAssessments)
	out["goals"] = exportGoalsToMaps(data.Goals)
	out["initiatives"] = exportInitiativesToMaps(data.Initiatives)
	out["onboarding"] = onboardingProgressToMap(data.Onboarding)
	out["recent_notes"] = exportNotesToMaps(data.RecentNotes)
	return out
}

func handoverExportToMap(data *core.HandoverExportData) map[string]any {
	out := personToMap(data.Person)
	out["personal_context"] = personalContextToMap(data.PersonalContext)
	out["active_goals"] = exportGoalsToMaps(data.ActiveGoals)
	out["growth_trajectory"] = growthTrajectoryToMaps(data.GrowthTrajectory)
	out["feedback_themes"] = data.FeedbackThemes
	out["working_style_preferences"] = data.WorkingStylePreferences
	out["shareable_notes"] = exportNotesToMaps(data.ShareableNotes)
	return out
}

func reviewExportToMap(data *core.ReviewExportData) map[string]any {
	out := personToMap(data.Person)
	out["note_groups"] = noteGroupsToMaps(data.NoteGroups)
	out["goal_history"] = goalGroupsToMaps(data.GoalHistory)
	out["growth_trajectory"] = growthTrajectoryToMaps(data.GrowthTrajectory)
	out["initiative_outcomes"] = initiativeGroupsToMaps(data.InitiativeOutcomes)
	out["evidence_notes"] = exportNotesToMaps(data.EvidenceNotes)
	return out
}

func growthAssessmentsToMaps(items []core.GrowthAssessmentExport) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		m := map[string]any{
			"id":             item.Assessment.ID,
			"dimension_id":   item.Assessment.DimensionID,
			"dimension_name": item.DimensionName,
			"rating":         item.Assessment.Rating,
			"assessed_at":    item.Assessment.AssessedAt.UTC().Format(time.RFC3339),
		}
		if item.Assessment.Note != "" {
			m["note"] = item.Assessment.Note
		}
		out = append(out, m)
	}
	return out
}

func growthTrajectoryToMaps(items []core.GrowthTrajectoryExport) []map[string]any {
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		assessments := make([]map[string]any, 0, len(item.Assessments))
		for _, assessment := range item.Assessments {
			entry := map[string]any{
				"id":          assessment.ID,
				"rating":      assessment.Rating,
				"assessed_at": assessment.AssessedAt.UTC().Format(time.RFC3339),
			}
			if assessment.Note != "" {
				entry["note"] = assessment.Note
			}
			assessments = append(assessments, entry)
		}
		out = append(out, map[string]any{
			"dimension_id":   item.DimensionID,
			"dimension_name": item.DimensionName,
			"assessments":    assessments,
		})
	}
	return out
}

func exportGoalsToMaps(goals []core.GoalEntry) []map[string]any {
	out := make([]map[string]any, 0, len(goals))
	for _, goal := range goals {
		out = append(out, goalToMap(goal.Goal, goal.DueState))
	}
	return out
}

func goalGroupsToMaps(groups []core.ExportGoalGroup) []map[string]any {
	out := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		items := make([]map[string]any, 0, len(group.Goals))
		for _, goal := range group.Goals {
			items = append(items, goalToMap(goal, core.DueStateNone))
		}
		out = append(out, map[string]any{
			"status": strings.ReplaceAll(group.Status, "_", "-"),
			"goals":  items,
		})
	}
	return out
}

func exportInitiativesToMaps(initiatives []*db.Initiative) []map[string]any {
	out := make([]map[string]any, 0, len(initiatives))
	for _, initiative := range initiatives {
		out = append(out, initiativeToMap(initiative))
	}
	return out
}

func initiativeGroupsToMaps(groups []core.InitiativeGroup) []map[string]any {
	out := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		items := make([]map[string]any, 0, len(group.Initiatives))
		for _, initiative := range group.Initiatives {
			items = append(items, initiativeToMap(initiative))
		}
		out = append(out, map[string]any{
			"status":      strings.ReplaceAll(group.Status, "_", "-"),
			"initiatives": items,
		})
	}
	return out
}

func exportNotesToMaps(notes []*db.Note) []map[string]any {
	out := make([]map[string]any, 0, len(notes))
	for _, note := range notes {
		out = append(out, noteToMap(note, ""))
	}
	return out
}

func noteGroupsToMaps(groups []core.ExportNoteGroup) []map[string]any {
	out := make([]map[string]any, 0, len(groups))
	for _, group := range groups {
		out = append(out, map[string]any{
			"category": strings.ReplaceAll(group.Category, "_", "-"),
			"notes":    exportNotesToMaps(group.Notes),
		})
	}
	return out
}
