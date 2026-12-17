package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
)

const growthListNameWidth = 24

type growthAddFlags struct {
	name        string
	group       string
	description string
	scale       string
	labels      []string
	sortOrder   int
}

type growthUpdateFlags struct {
	name        string
	group       string
	description string
	scale       string
	labels      []string
	sortOrder   int
}

func newGrowthCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "growth",
		Short: "Manage the growth dimension catalog",
	}
	cmd.AddCommand(newGrowthListCmd(app))
	cmd.AddCommand(newGrowthAddCmd(app))
	cmd.AddCommand(newGrowthUpdateCmd(app))
	cmd.AddCommand(newGrowthDeleteCmd(app))
	cmd.AddCommand(newGrowthAssessCmd(app))
	cmd.AddCommand(newGrowthViewCmd(app))
	return cmd
}

func newGrowthListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List growth dimensions",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			dims, err := newGrowthService(app).ListDimensions(cmd.Context())
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeGrowthListJSON(cmd, dims)
			}
			return writeGrowthListHuman(cmd, dims)
		}),
	}
}

func newGrowthAddCmd(app *App) *cobra.Command {
	var flags growthAddFlags

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a growth dimension",
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			scaleMin, scaleMax, err := parseScaleFlag(flags.scale)
			if err != nil {
				return renderError(cmd, err)
			}
			labelInputs, err := parseLabelFlags(flags.labels)
			if err != nil {
				return renderError(cmd, err)
			}
			dim, err := newGrowthService(app).AddDimension(cmd.Context(), core.AddDimensionInput{
				Name:        flags.name,
				GroupName:   flags.group,
				Description: flags.description,
				ScaleMin:    scaleMin,
				ScaleMax:    scaleMax,
				SortOrder:   flags.sortOrder,
				Labels:      labelInputs,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeGrowthDimJSON(cmd, dim)
			}
			return renderSuccess(cmd, "Growth dimension created: %q", dim.Name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "Dimension name (required)")
	cmd.Flags().StringVar(&flags.group, "group", "", "Optional group/category")
	cmd.Flags().StringVar(&flags.description, "description", "", "Optional description")
	cmd.Flags().StringVar(&flags.scale, "scale", "1:5", "Scale range in min:max format (e.g. 1:5)")
	cmd.Flags().StringArrayVar(&flags.labels, "label", nil,
		"Level label in level=text format (repeatable, e.g. 1=Developing)")
	cmd.Flags().IntVar(&flags.sortOrder, "sort-order", 0, "Sort order")
	return cmd
}

func newGrowthUpdateCmd(app *App) *cobra.Command {
	var flags growthUpdateFlags

	cmd := &cobra.Command{
		Use:   "update <dimension-id>",
		Short: "Update a growth dimension",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			input := core.UpdateDimensionInput{}

			if cmd.Flags().Changed("name") {
				input.Name = &flags.name
			}
			if cmd.Flags().Changed("group") {
				input.GroupName = &flags.group
			}
			if cmd.Flags().Changed("description") {
				input.Description = &flags.description
			}
			if cmd.Flags().Changed("scale") {
				scaleMin, scaleMax, err := parseScaleFlag(flags.scale)
				if err != nil {
					return renderError(cmd, err)
				}
				input.ScaleMin = &scaleMin
				input.ScaleMax = &scaleMax
			}
			if cmd.Flags().Changed("label") {
				labelInputs, err := parseLabelFlags(flags.labels)
				if err != nil {
					return renderError(cmd, err)
				}
				input.Labels = labelInputs
			}
			if cmd.Flags().Changed("sort-order") {
				input.SortOrder = &flags.sortOrder
			}

			dim, err := newGrowthService(app).UpdateDimension(cmd.Context(), args[0], input)
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeGrowthDimJSON(cmd, dim)
			}
			return renderSuccess(cmd, "Growth dimension updated: %s %q", shortID(dim.ID), dim.Name)
		}),
	}

	cmd.Flags().StringVar(&flags.name, "name", "", "New dimension name")
	cmd.Flags().StringVar(&flags.group, "group", "", "New group/category")
	cmd.Flags().StringVar(&flags.description, "description", "", "New description")
	cmd.Flags().StringVar(&flags.scale, "scale", "", "New scale range in min:max format")
	cmd.Flags().StringArrayVar(&flags.labels, "label", nil, "Level label in level=text format (repeatable)")
	cmd.Flags().IntVar(&flags.sortOrder, "sort-order", 0, "New sort order")
	return cmd
}

func newGrowthDeleteCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <dimension-id>",
		Short: "Delete a growth dimension",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			if err := newGrowthService(app).DeleteDimension(cmd.Context(), args[0]); err != nil {
				return renderError(cmd, err)
			}
			return renderSuccess(cmd, "Growth dimension deleted: %s", args[0])
		}),
	}
}

func newGrowthService(app *App) *core.GrowthService {
	return core.NewGrowthService(db.NewGrowthRepository(app.DB))
}

func newGrowthAssessCmd(app *App) *cobra.Command {
	var dimension string
	var rating int
	var note string

	cmd := &cobra.Command{
		Use:   "assess <person>",
		Short: "Record a growth assessment for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			personSvc := core.NewPersonService(db.NewPersonRepository(app.DB))
			person, err := personSvc.ResolvePerson(cmd.Context(), args[0])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}

			a, err := newGrowthService(app).RecordAssessment(cmd.Context(), core.RecordAssessmentInput{
				PersonID:    person.ID,
				DimensionID: dimension,
				Rating:      rating,
				Note:        note,
			})
			if err != nil {
				return renderError(cmd, err)
			}
			if app.JSONOutput {
				return writeGrowthAssessmentJSON(cmd, a)
			}
			renderer := rendererForCommand(cmd)
			return renderSuccess(
				cmd,
				"Assessment recorded: %s %s rating=%d",
				shortID(a.DimensionID),
				formatPersonName(renderer, person.Name),
				a.Rating,
			)
		}),
	}

	cmd.Flags().StringVar(&dimension, "dimension", "", "Dimension ID (required)")
	cmd.Flags().IntVar(&rating, "rating", 0, "Numeric rating (required)")
	cmd.Flags().StringVar(&note, "note", "", "Optional assessment note")
	_ = cmd.MarkFlagRequired("dimension")
	_ = cmd.MarkFlagRequired("rating")
	return cmd
}

func newGrowthViewCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "view <person>",
		Short: "View growth profile for a person",
		Args:  cobra.ExactArgs(1),
		RunE: wrapRunE(app, func(cmd *cobra.Command, args []string) error {
			personSvc := core.NewPersonService(db.NewPersonRepository(app.DB))
			person, err := personSvc.ResolvePerson(cmd.Context(), args[0])
			if err != nil {
				return renderPersonLifecycleError(cmd, err)
			}

			profile, err := newGrowthService(app).GetGrowthProfile(cmd.Context(), person.ID)
			if err != nil {
				return renderError(cmd, err)
			}

			dims, err := newGrowthService(app).ListDimensions(cmd.Context())
			if err != nil {
				return renderError(cmd, err)
			}
			dimMap := buildDimMap(dims)

			if app.JSONOutput {
				return writeGrowthProfileJSON(cmd, profile, dimMap)
			}
			return writeGrowthProfileHuman(cmd, person.Name, profile, dimMap)
		}),
	}
}

func buildDimMap(dims []*db.GrowthDimension) map[string]*db.GrowthDimension {
	m := make(map[string]*db.GrowthDimension, len(dims))
	for _, d := range dims {
		m[d.ID] = d
	}
	return m
}

func writeGrowthProfileHuman(
	cmd *cobra.Command, personName string,
	profile *core.GrowthProfileView, dimMap map[string]*db.GrowthDimension,
) error {
	w := cmd.OutOrStdout()
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintf(
		w,
		"%s%s\n",
		renderer.Colorize("header", "Growth Profile: "),
		formatPersonName(renderer, personName),
	); err != nil {
		return err
	}
	if len(profile.Latest) == 0 {
		return renderActionableHint(
			cmd,
			formatPersonScopedText(renderer, "No growth assessments for ", personName, ". Record one: "),
			fmt.Sprintf("whet growth assess %s --dimension ... --rating ...", quoteHintArg(personName)),
		)
	}
	if _, err := fmt.Fprintln(w); err != nil {
		return err
	}
	now := time.Now()
	ratingLabelWidth := growthRatingLabelWidth(dimMap)
	if err := writeGrowthProfileSectionHeader(cmd, "LATEST ASSESSMENTS", renderer); err != nil {
		return err
	}
	for _, a := range profile.Latest {
		date := formatGrowthAssessmentDate(a.AssessedAt, renderer, now)
		line := formatGrowthAssessmentLineWithLabelWidth(a, dimMap, renderer, date, ratingLabelWidth)
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	if len(profile.History) > 0 {
		if _, err := fmt.Fprintln(w); err != nil {
			return err
		}
		if err := writeGrowthProfileSectionHeader(cmd, "HISTORY", renderer); err != nil {
			return err
		}
		for _, h := range profile.History {
			for _, a := range h.Assessments {
				date := formatGrowthAssessmentDate(a.AssessedAt, renderer, now)
				line := formatGrowthAssessmentLineWithLabelWidth(a, dimMap, renderer, date, ratingLabelWidth)
				if _, err := fmt.Fprintln(w, line); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func writeGrowthProfileSectionHeader(cmd *cobra.Command, title string, renderer display.Renderer) error {
	_, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("header", strings.ToUpper(title)))
	return err
}

func writeAssessmentLineHuman(
	w interface{ Write([]byte) (int, error) },
	a *core.GrowthAssessmentView,
	dimMap map[string]*db.GrowthDimension,
	renderer display.Renderer,
) error {
	dim := dimMap[a.DimensionID]
	dimName := a.DimensionID
	if dim != nil {
		dimName = dim.Name
	}
	line := fmt.Sprintf("  %-30s  %d  %s", dimName, a.Rating, renderer.FormatDate(a.AssessedAt))
	if a.Note != "" {
		line += fmt.Sprintf("  %q", a.Note)
	}
	_, err := fmt.Fprintln(w, line)
	return err
}

func formatGrowthAssessmentLine(
	a *core.GrowthAssessmentView,
	dimMap map[string]*db.GrowthDimension,
	renderer display.Renderer,
	date string,
) string {
	return formatGrowthAssessmentLineWithLabelWidth(a, dimMap, renderer, date, growthRatingLabelWidth(dimMap))
}

func formatGrowthAssessmentLineWithLabelWidth(
	a *core.GrowthAssessmentView,
	dimMap map[string]*db.GrowthDimension,
	renderer display.Renderer,
	date string,
	ratingLabelWidth int,
) string {
	dim := dimMap[a.DimensionID]
	dimName := a.DimensionID
	scaleMax := a.Rating
	if dim != nil {
		dimName = dim.Name
		scaleMax = dim.ScaleMax
	}
	parts := []string{
		display.PadRight(dimName, prepLabelWidth),
		renderer.ProgressBar(a.Rating, scaleMax, prepBarWidth),
	}
	if label := prepDimensionLabel(dim, a.Rating); label != "" {
		parts = append(parts, display.PadRight(label, ratingLabelWidth))
	}
	if date != "" {
		parts = append(parts, date)
	}
	if note := strings.TrimSpace(a.Note); note != "" {
		parts = append(parts, fmt.Sprintf("%q", note))
	}
	return strings.Join(parts, "  ")
}

func growthRatingLabelWidth(dimMap map[string]*db.GrowthDimension) int {
	width := 0
	for _, dim := range dimMap {
		for _, label := range dim.Labels {
			if labelWidth := utf8.RuneCountInString(label.Label); labelWidth > width {
				width = labelWidth
			}
		}
	}
	return width
}

func formatGrowthHistoryDate(value time.Time, renderer display.Renderer, now time.Time) string {
	return formatGrowthAssessmentDate(value, renderer, now)
}

func formatGrowthAssessmentDate(value time.Time, renderer display.Renderer, now time.Time) string {
	location := now.Location()
	valueInLocation := value.In(location)
	valueDay := time.Date(
		valueInLocation.Year(), valueInLocation.Month(), valueInLocation.Day(),
		0, 0, 0, 0, location,
	)
	nowDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	days := int(nowDay.Sub(valueDay).Hours() / 24)

	switch {
	case days == 0:
		return "today"
	case days >= 1 && days <= 14:
		return fmt.Sprintf("%d days ago", days)
	default:
		return renderer.FormatDate(valueInLocation)
	}
}

func writeGrowthProfileJSON(
	cmd *cobra.Command,
	profile *core.GrowthProfileView,
	dimMap map[string]*db.GrowthDimension,
) error {
	latest := make([]map[string]any, 0, len(profile.Latest))
	for _, a := range profile.Latest {
		latest = append(latest, assessmentViewToMap(a, dimMap))
	}

	history := make([]map[string]any, 0, len(profile.History))
	for _, h := range profile.History {
		dim := dimMap[h.DimensionID]
		dimName := h.DimensionID
		if dim != nil {
			dimName = dim.Name
		}
		assessments := make([]map[string]any, 0, len(h.Assessments))
		for _, a := range h.Assessments {
			assessments = append(assessments, assessmentViewToMap(a, dimMap))
		}
		history = append(history, map[string]any{
			"dimension_id":   h.DimensionID,
			"dimension_name": dimName,
			"assessments":    assessments,
		})
	}

	return writeJSON(cmd, map[string]any{
		"person_id": profile.PersonID,
		"latest":    latest,
		"history":   history,
	})
}

func assessmentViewToMap(a *core.GrowthAssessmentView, dimMap map[string]*db.GrowthDimension) map[string]any {
	dim := dimMap[a.DimensionID]
	dimName := a.DimensionID
	if dim != nil {
		dimName = dim.Name
	}
	m := map[string]any{
		"id":             a.ID,
		"dimension_id":   a.DimensionID,
		"dimension_name": dimName,
		"rating":         a.Rating,
		"assessed_at":    a.AssessedAt.UTC().Format(time.RFC3339),
	}
	if a.Note != "" {
		m["note"] = a.Note
	}
	return m
}

func writeGrowthAssessmentJSON(cmd *cobra.Command, a *db.GrowthAssessment) error {
	m := map[string]any{
		"id":           a.ID,
		"person_id":    a.PersonID,
		"dimension_id": a.DimensionID,
		"rating":       a.Rating,
		"assessed_at":  a.AssessedAt.UTC().Format(time.RFC3339),
	}
	if a.Note != "" {
		m["note"] = a.Note
	}
	return writeJSON(cmd, m)
}

// parseScaleFlag parses a "min:max" string into two integers.
func parseScaleFlag(scale string) (int, int, error) {
	parts := strings.SplitN(scale, ":", 2)
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("invalid scale format %q: expected min:max (e.g. 1:5)", scale)
	}
	scaleMin, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid scale min value %q: must be an integer", parts[0])
	}
	scaleMax, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid scale max value %q: must be an integer", parts[1])
	}
	return scaleMin, scaleMax, nil
}

// parseLabelFlags parses "level=text" strings into LabelInput values.
func parseLabelFlags(labels []string) ([]core.LabelInput, error) {
	result := make([]core.LabelInput, 0, len(labels))
	for _, raw := range labels {
		idx := strings.IndexByte(raw, '=')
		if idx <= 0 {
			return nil, fmt.Errorf("invalid label format %q: expected level=text (e.g. 1=Developing)", raw)
		}
		levelStr := strings.TrimSpace(raw[:idx])
		text := raw[idx+1:]
		level, err := strconv.Atoi(levelStr)
		if err != nil {
			return nil, fmt.Errorf("invalid label level %q: must be an integer", levelStr)
		}
		result = append(result, core.LabelInput{Level: level, Label: text})
	}
	return result, nil
}

func writeGrowthListHuman(cmd *cobra.Command, dims []*db.GrowthDimension) error {
	renderer := rendererForCommand(cmd)
	if _, err := fmt.Fprintln(cmd.OutOrStdout(), renderer.Colorize("header", "Growth dimensions:")); err != nil {
		return err
	}
	if len(dims) == 0 {
		return renderActionableHint(
			cmd,
			"No growth dimensions configured. Add one: ",
			"whet growth add --name \"...\"",
		)
	}
	for _, dim := range dims {
		line := formatDimensionHuman(dim, renderer)
		if _, err := fmt.Fprintln(cmd.OutOrStdout(), line); err != nil {
			return err
		}
	}
	return nil
}

func formatDimensionHuman(dim *db.GrowthDimension, renderer display.Renderer) string {
	parts := []string{
		"- " + renderer.Colorize("label", "["+shortID(dim.ID)+"]"),
		display.PadRight(dim.Name, growthListNameWidth),
		fmt.Sprintf("scale %d-%d", dim.ScaleMin, dim.ScaleMax),
	}
	if dim.GroupName != "" {
		parts = append(parts, renderer.Colorize("label", "["+dim.GroupName+"]"))
	}
	if len(dim.Labels) > 0 {
		parts = append(parts, growthDimensionLabels(dim))
	}
	return strings.TrimRight(strings.Join(parts, "  "), " ")
}

func growthDimensionLabels(dim *db.GrowthDimension) string {
	labelParts := make([]string, 0, len(dim.Labels))
	for _, l := range dim.Labels {
		labelParts = append(labelParts, fmt.Sprintf("%d=%s", l.Level, l.Label))
	}
	return strings.Join(labelParts, ", ")
}

func writeGrowthListJSON(cmd *cobra.Command, dims []*db.GrowthDimension) error {
	out := make([]map[string]any, 0, len(dims))
	for _, dim := range dims {
		out = append(out, growthDimToMap(dim))
	}
	return writeJSON(cmd, out)
}

func writeGrowthDimJSON(cmd *cobra.Command, dim *db.GrowthDimension) error {
	return writeJSON(cmd, growthDimToMap(dim))
}

func growthDimToMap(dim *db.GrowthDimension) map[string]any {
	out := map[string]any{
		"id":         dim.ID,
		"name":       dim.Name,
		"scale_min":  dim.ScaleMin,
		"scale_max":  dim.ScaleMax,
		"sort_order": dim.SortOrder,
		"created_at": dim.CreatedAt.UTC().Format(time.RFC3339),
	}
	if dim.GroupName != "" {
		out["group"] = dim.GroupName
	}
	if dim.Description != "" {
		out["description"] = dim.Description
	}
	labels := make([]map[string]any, 0, len(dim.Labels))
	for _, l := range dim.Labels {
		labels = append(labels, map[string]any{
			"level": l.Level,
			"label": l.Label,
		})
	}
	out["labels"] = labels
	return out
}
