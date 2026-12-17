package markdown

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
)

var handoverTemplate = template.Must(template.New("handover").Funcs(template.FuncMap{
	"displayDate":         profileDisplayDate,
	"displayDateTime":     profileDisplayDateTime,
	"displayBirthday":     profileDisplayBirthday,
	"displayRelationship": displayProfileValue,
	"hasContext":          profileHasContext,
	"goalLine":            profileGoalLine,
	"trajectoryLine":      growthTrajectoryLine,
	"noteLine":            shareableNoteLine,
}).Parse(handoverTemplateText))

// RenderHandover renders the manager handover export as Markdown.
func RenderHandover(data *core.HandoverExportData, options ProfileRenderOptions) (string, error) {
	if data == nil || data.Person == nil {
		return "", fmt.Errorf("handover data is required")
	}

	var buf bytes.Buffer
	err := handoverTemplate.Execute(&buf, struct {
		Data       *core.HandoverExportData
		DateFormat string
	}{
		Data:       data,
		DateFormat: profileDateFormat(options.DateFormat),
	})
	if err != nil {
		return "", fmt.Errorf("render handover markdown: %w", err)
	}
	return strings.TrimSpace(buf.String()) + "\n", nil
}

func growthTrajectoryLine(assessment *db.GrowthAssessment, layout string) string {
	line := fmt.Sprintf("%s: rating %d", profileDisplayDateTime(assessment.AssessedAt, layout), assessment.Rating)
	if assessment.Note != "" {
		line += " - " + assessment.Note
	}
	return line
}

func shareableNoteLine(note *db.Note, layout string) string {
	line := profileDisplayDateTime(note.CreatedAt, layout)
	if note.Category != "" {
		line += " [" + displayProfileValue(note.Category) + "]"
	}
	line += " " + note.Content
	return line
}

const handoverTemplateText = `
# Manager Handover: {{ .Data.Person.Name }}

## Details

- ID: {{ .Data.Person.ID }}
- Name: {{ .Data.Person.Name }}
- Relationship: {{ displayRelationship .Data.Person.Relationship }}
- Status: {{ .Data.Person.Status }}
{{- if .Data.Person.Role }}
- Role: {{ .Data.Person.Role }}
{{- end }}
{{- if .Data.Person.Level }}
- Level: {{ .Data.Person.Level }}
{{- end }}
{{- if .Data.Person.StartDate }}
- Start date: {{ displayDate .Data.Person.StartDate .DateFormat }}
{{- end }}

## Personal Context

{{- if hasContext .Data.PersonalContext }}
{{- if .Data.PersonalContext.Birthday }}
- Birthday: {{ displayBirthday .Data.PersonalContext.Birthday }}
{{- end }}
{{- range .Data.PersonalContext.Entries }}
- {{ .Key }}:
  {{- range .Values }}
  - {{ . }}
  {{- end }}
{{- end }}
{{- else }}
None.
{{- end }}

## Active Goals

{{- if .Data.ActiveGoals }}
{{- range .Data.ActiveGoals }}
- {{ goalLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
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

## Feedback Themes

{{- if .Data.FeedbackThemes }}
{{- range .Data.FeedbackThemes }}
- {{ . }}
{{- end }}
{{- else }}
None.
{{- end }}

## Working Style Preferences

{{- if .Data.WorkingStylePreferences }}
{{- range .Data.WorkingStylePreferences }}
- {{ . }}
{{- end }}
{{- else }}
None.
{{- end }}

## Shareable Notes

{{- if .Data.ShareableNotes }}
{{- range .Data.ShareableNotes }}
- {{ noteLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}
`
