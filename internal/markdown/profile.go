package markdown

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
)

const defaultDateFormat = "2006-01-02"

// ProfileRenderOptions controls markdown rendering for profile exports.
type ProfileRenderOptions struct {
	DateFormat string
}

var profileTemplate = template.Must(template.New("profile").Funcs(template.FuncMap{
	"displayDate":          profileDisplayDate,
	"displayDateTime":      profileDisplayDateTime,
	"displayBirthday":      profileDisplayBirthday,
	"growthAssessmentLine": profileGrowthAssessmentLine,
	"goalLine":             profileGoalLine,
	"recentNoteLine":       profileRecentNoteLine,
	"displayRelationship":  displayProfileValue,
	"displayCategory":      displayProfileValue,
	"hasContext":           profileHasContext,
}).Parse(profileTemplateText))

// RenderProfile renders a standalone markdown profile document via text/template.
func RenderProfile(data *core.PersonExportData, options ProfileRenderOptions) (string, error) {
	if data == nil || data.Person == nil {
		return "", fmt.Errorf("profile data is required")
	}

	view := profileTemplateData{
		Data:       data,
		DateFormat: profileDateFormat(options.DateFormat),
	}

	var buf bytes.Buffer
	if err := profileTemplate.Execute(&buf, view); err != nil {
		return "", fmt.Errorf("render profile markdown: %w", err)
	}
	return strings.TrimSpace(buf.String()) + "\n", nil
}

type profileTemplateData struct {
	Data       *core.PersonExportData
	DateFormat string
}

func profileDateFormat(value string) string {
	if strings.TrimSpace(value) == "" {
		return defaultDateFormat
	}
	return value
}

func profileDisplayDate(value string, layout string) string {
	if strings.TrimSpace(value) == "" {
		return ""
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return value
	}
	return parsed.UTC().Format(layout)
}

func profileDisplayDateTime(value time.Time, layout string) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(layout)
}

func profileHasContext(profile *core.PersonalContextProfile) bool {
	return profile != nil && !profile.IsEmpty()
}

func profileDisplayBirthday(birthday any) string {
	view, ok := profileBirthdayFromAny(birthday)
	if !ok {
		return ""
	}
	if view.Year != nil {
		return time.Date(*view.Year, time.Month(view.Month), view.Day, 0, 0, 0, 0, time.UTC).
			Format("02 Jan 2006")
	}
	return time.Date(2000, time.Month(view.Month), view.Day, 0, 0, 0, 0, time.UTC).Format("02 Jan")
}

type profileBirthday struct {
	Month int
	Day   int
	Year  *int
}

func profileBirthdayFromAny(birthday any) (profileBirthday, bool) {
	switch v := birthday.(type) {
	case *db.Birthday:
		if v == nil {
			return profileBirthday{}, false
		}
		return profileBirthday{Month: v.Month, Day: v.Day, Year: v.Year}, true
	case *core.BirthdayView:
		if v == nil {
			return profileBirthday{}, false
		}
		return profileBirthday{Month: v.Month, Day: v.Day, Year: v.Year}, true
	default:
		return profileBirthday{}, false
	}
}

func profileGrowthAssessmentLine(item core.GrowthAssessmentExport, layout string) string {
	line := fmt.Sprintf(
		"%s: rating %d on %s",
		item.DimensionName,
		item.Assessment.Rating,
		profileDisplayDateTime(item.Assessment.AssessedAt, layout),
	)
	if item.Assessment.Note != "" {
		line += " - " + item.Assessment.Note
	}
	return line
}

func profileGoalLine(entry core.GoalEntry, layout string) string {
	status := displayProfileValue(entry.Goal.Status)
	if entry.DueState != core.DueStateNone {
		status += ", " + displayProfileValue(string(entry.DueState))
	}
	line := fmt.Sprintf("%s [%s]", entry.Goal.Title, status)
	if entry.Goal.DueDate != "" {
		line += " due " + profileDisplayDate(entry.Goal.DueDate, layout)
	}
	return line
}

func profileRecentNoteLine(note *db.Note, layout string) string {
	line := profileDisplayDateTime(note.CreatedAt, layout)
	if note.Category != "" {
		line += " [" + displayProfileValue(note.Category) + "]"
	}
	line += " [" + note.Visibility + "] " + note.Content
	return line
}

func displayProfileValue(value string) string {
	return strings.ReplaceAll(value, "_", "-")
}

const profileTemplateText = `
# Person Profile: {{ .Data.Person.Name }}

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
{{- if .Data.Person.NextMeetingAt }}
- Next meeting: {{ displayDateTime .Data.Person.NextMeetingAt .DateFormat }}
{{- end }}
{{- if .Data.Person.MeetingCadenceDays }}
- Meeting cadence: {{ .Data.Person.MeetingCadenceDays }} days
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

## Growth Assessments

{{- if .Data.GrowthAssessments }}
{{- range .Data.GrowthAssessments }}
- {{ growthAssessmentLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}

## Goals

{{- if .Data.Goals }}
{{- range .Data.Goals }}
- {{ goalLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}

## Initiatives

{{- if .Data.Initiatives }}
{{- range .Data.Initiatives }}
- {{ .Title }}{{ if .Description }} - {{ .Description }}{{ end }}
{{- end }}
{{- else }}
None.
{{- end }}

## Onboarding

{{- if .Data.Onboarding }}
- Template: {{ .Data.Onboarding.TemplateName }}
- Completed milestones: {{ .Data.Onboarding.CompletedMilestones }}
- Pending milestones: {{ .Data.Onboarding.PendingMilestones }}
### Overdue
{{- if .Data.Onboarding.Overdue }}
{{- range .Data.Onboarding.Overdue }}
- {{ .Title }}{{ if .ExpectedDate }} ({{ displayDate .ExpectedDate $.DateFormat }}){{ end }}
{{- end }}
{{- else }}
None.
{{- end }}
### Current
{{- if .Data.Onboarding.Current }}
{{- range .Data.Onboarding.Current }}
- {{ .Title }}{{ if .ExpectedDate }} ({{ displayDate .ExpectedDate $.DateFormat }}){{ end }}
{{- end }}
{{- else }}
None.
{{- end }}
### Upcoming
{{- if .Data.Onboarding.Upcoming }}
{{- range .Data.Onboarding.Upcoming }}
- {{ .Title }}{{ if .ExpectedDate }} ({{ displayDate .ExpectedDate $.DateFormat }}){{ end }}
{{- end }}
{{- else }}
None.
{{- end }}
{{- else }}
None.
{{- end }}

## Recent Notes

{{- if .Data.RecentNotes }}
{{- range .Data.RecentNotes }}
- {{ recentNoteLine . $.DateFormat }}
{{- end }}
{{- else }}
None.
{{- end }}
`
