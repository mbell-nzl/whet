package markdown

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
)

var reviewTemplate = template.Must(template.New("review").Funcs(template.FuncMap{
	"displayDate":     profileDisplayDate,
	"displayDateTime": profileDisplayDateTime,
	"displayCategory": displayProfileValue,
	"displayStatus":   displayProfileValue,
	"noteLine":        shareableNoteLine,
	"goalHistoryLine": reviewGoalLine,
	"trajectoryLine":  growthTrajectoryLine,
	"initiativeLine":  reviewInitiativeLine,
	"evidenceLine":    reviewEvidenceLine,
	"titleCase":       reviewTitleCase,
}).Parse(reviewTemplateText))

// RenderReview renders the review-preparation export as Markdown.
func RenderReview(data *core.ReviewExportData, options ProfileRenderOptions) (string, error) {
	if data == nil || data.Person == nil {
		return "", fmt.Errorf("review data is required")
	}

	var buf bytes.Buffer
	err := reviewTemplate.Execute(&buf, struct {
		Data       *core.ReviewExportData
		DateFormat string
	}{
		Data:       data,
		DateFormat: profileDateFormat(options.DateFormat),
	})
	if err != nil {
		return "", fmt.Errorf("render review markdown: %w", err)
	}
	return strings.TrimSpace(buf.String()) + "\n", nil
}

func reviewGoalLine(goal *db.Goal, layout string) string {
	line := goal.Title
	if goal.DueDate != "" {
		line += " due " + profileDisplayDate(goal.DueDate, layout)
	}
	if goal.CompletedAt != nil {
		line += " completed " + profileDisplayDateTime(*goal.CompletedAt, layout)
	}
	return line
}

func reviewInitiativeLine(initiative any) string {
	view, ok := reviewInitiativeFromAny(initiative)
	if !ok {
		return ""
	}
	line := view.Title
	if view.Description != "" {
		line += " - " + view.Description
	}
	if view.EndDate != "" {
		line += " (ended " + view.EndDate + ")"
	}
	return line
}

type reviewInitiative struct {
	Title       string
	Description string
	EndDate     string
}

func reviewInitiativeFromAny(initiative any) (reviewInitiative, bool) {
	switch v := initiative.(type) {
	case *db.Initiative:
		if v == nil {
			return reviewInitiative{}, false
		}
		return reviewInitiative{
			Title:       v.Title,
			Description: v.Description,
			EndDate:     v.EndDate,
		}, true
	case *core.InitiativeRecordView:
		if v == nil {
			return reviewInitiative{}, false
		}
		return reviewInitiative{
			Title:       v.Title,
			Description: v.Description,
			EndDate:     v.EndDate,
		}, true
	default:
		return reviewInitiative{}, false
	}
}

func reviewEvidenceLine(note *db.Note, layout string) string {
	line := profileDisplayDateTime(note.CreatedAt, layout) + " " + note.Content
	if len(note.References) > 0 {
		line += " [" + strings.Join(note.References, ", ") + "]"
	}
	return line
}

func reviewTitleCase(value string) string {
	if value == "" {
		return ""
	}
	parts := strings.Split(strings.ReplaceAll(value, "-", " "), " ")
	for i, part := range parts {
		if part == "" {
			continue
		}
		parts[i] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}

const reviewTemplateText = `
# Review Preparation: {{ .Data.Person.Name }}

## Details

- ID: {{ .Data.Person.ID }}
- Name: {{ .Data.Person.Name }}
- Relationship: {{ displayStatus .Data.Person.Relationship }}
- Status: {{ .Data.Person.Status }}

## Notes by Category

{{- range .Data.NoteGroups }}
### {{ if eq .Category "win" }}Wins
{{ else if eq .Category "feedback" }}Feedback
{{ else if eq .Category "concern" }}Concerns
{{ else if eq .Category "observation" }}Observations
{{ else }}Follow-ups
{{ end }}
{{- if .Notes }}
{{- range .Notes }}
- {{ noteLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}
{{- end }}

## Goal Completion History

{{- range .Data.GoalHistory }}
### {{ if eq .Status "in_progress" }}In Progress
{{ else if eq .Status "not_started" }}Not Started
{{ else }}{{ .Status | displayStatus | titleCase }}
{{ end }}
{{- if .Goals }}
{{- range .Goals }}
- {{ goalHistoryLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}
{{- end }}

## Growth Trajectory

{{- if .Data.GrowthTrajectory }}
{{- range .Data.GrowthTrajectory }}
### {{ .DimensionName }}
{{- if .Assessments }}
{{- range .Assessments }}
- {{ trajectoryLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}
{{- end }}
{{- else }}
None.
{{- end }}

## Initiative Outcomes

{{- if .Data.InitiativeOutcomes }}
{{- range .Data.InitiativeOutcomes }}
### {{ .Status | displayStatus | titleCase }}
{{- if .Initiatives }}
{{- range .Initiatives }}
- {{ initiativeLine . }}
{{- end }}
{{- else }}
None.
{{- end }}
{{- end }}
{{- else }}
None.
{{- end }}

## Evidence

{{- if .Data.EvidenceNotes }}
{{- range .Data.EvidenceNotes }}
- {{ evidenceLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}
`
