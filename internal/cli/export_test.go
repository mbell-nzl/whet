package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportCLI_ProfileMarkdownToStdout(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir,
		"person", "add",
		"--name", "Alex Chen",
		"--role", "Engineer",
		"--level", "IC4",
		"--start-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "hobby", "--value", "bouldering"))
	require.NoError(t, runRootCmd(dir,
		"goal", "add", "alex",
		"--title", "Ship onboarding checklist",
		"--due", "2026-04-12",
	))
	require.NoError(t, runRootCmd(dir, "initiative", "add", "--title", "Platform redesign", "--person", "alex"))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Captured launch feedback",
		"--category", "feedback",
	))
	require.NoError(t, runRootCmd(dir, "onboarding", "assign", "alex", "--template", "new-grad"))
	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", getFirstDimensionID(t, dir),
		"--rating", "4",
		"--note", "Sharper stakeholder updates",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "export", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "# Person Profile: Alex Chen")
	assert.Contains(t, stdout, "## Details")
	assert.Contains(t, stdout, "## Personal Context")
	assert.Contains(t, stdout, "## Growth Assessments")
	assert.Contains(t, stdout, "## Goals")
	assert.Contains(t, stdout, "## Initiatives")
	assert.Contains(t, stdout, "## Onboarding")
	assert.Contains(t, stdout, "## Recent Notes")

	stdout, stderr, err = runRootCmdWithOutput(dir, "export", "alex", "--format", "md")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "# Person Profile: Alex Chen")
}

func TestExportCLI_OutputFileWritesProfile(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	outputPath := filepath.Join(t.TempDir(), "alex-profile.md")
	stdout, stderr, err := runRootCmdWithOutput(dir, "export", "alex", "--output", outputPath)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Empty(t, stdout)

	content := readFile(t, outputPath)
	assert.Contains(t, content, "# Person Profile: Alex Chen")
}

func TestExportCLI_JSONOutputReturnsProfilePayload(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "note", "add", "--person", "alex", "--content", "Captured launch feedback"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "export", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Alex Chen", payload["name"])
	assert.Equal(t, "report", payload["relationship"])

	recentNotes, ok := payload["recent_notes"].([]any)
	require.True(t, ok)
	require.Len(t, recentNotes, 1)
}

func TestExportCLI_RendersUnknownPersonAndFileWriteErrors(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "export", "alex")
	require.Error(t, err)
	assert.Contains(t, stderr, "No person matched")

	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err = runRootCmdWithOutput(dir, "export", "alex", "--output", t.TempDir())
	require.Error(t, err)
	assert.Contains(t, stderr, "write export file")
}

func TestExportCLI_HandoverMarkdownAndOutputFile(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen", "--role", "Engineer"))
	require.NoError(t, runRootCmd(dir,
		"context", "add", "alex",
		"--key", "working-style",
		"--value", "Prefers written follow-ups",
	))
	require.NoError(t, runRootCmd(dir, "goal", "add", "alex", "--title", "Ship roadmap"))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Share this in the handover",
		"--category", "feedback",
		"--visibility", "shareable",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Private calibration note",
		"--category", "concern",
		"--visibility", "private",
	))
	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", getFirstDimensionID(t, dir),
		"--rating", "4",
		"--note", "Sharper updates",
	))

	outputPath := filepath.Join(t.TempDir(), "alex-handover.md")
	stdout, stderr, err := runRootCmdWithOutput(dir,
		"export", "alex",
		"--handover",
		"--format", "md",
		"--output", outputPath,
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Empty(t, stdout)

	content := readFile(t, outputPath)
	assert.Contains(t, content, "# Manager Handover: Alex Chen")
	assert.Contains(t, content, "## Feedback Themes")
	assert.Contains(t, content, "Share this in the handover")
	assert.NotContains(t, content, "Private calibration note")
	assert.Contains(t, content, "Prefers written follow-ups")
}

func TestExportCLI_HandoverJSONExcludesPrivateNotes(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen", "--role", "Engineer"))
	require.NoError(t, runRootCmd(dir,
		"context", "add", "alex",
		"--key", "working-style",
		"--value", "Prefers written follow-ups",
	))
	require.NoError(t, runRootCmd(dir, "goal", "add", "alex", "--title", "Ship roadmap"))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Share this in the handover",
		"--category", "feedback",
		"--visibility", "shareable",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Private calibration note",
		"--category", "concern",
		"--visibility", "private",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "export", "alex", "--handover")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))

	shareableNotes, ok := payload["shareable_notes"].([]any)
	require.True(t, ok)
	require.Len(t, shareableNotes, 1)

	note, ok := shareableNotes[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Share this in the handover", note["content"])
	assert.Equal(t, "shareable", note["visibility"])
	assert.NotContains(t, stdout, "Private calibration note")
}

func TestExportCLI_ReviewMarkdownJSONAndConflictingFlags(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "goal", "add", "alex", "--title", "Delivered migration"))
	require.NoError(t, runRootCmd(dir, "goal", "add", "alex", "--title", "Lead roadmap"))
	require.NoError(t, runRootCmd(dir, "goal", "status", getFirstGoalID(t, dir), "--status", "completed"))
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Launch program",
		"--person", "alex",
	))
	require.NoError(t, runRootCmd(dir,
		"initiative", "status", getFirstInitiativeID(t, dir),
		"--status", "completed",
		"--end-date", "2026-04-08",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Won the customer demo",
		"--category", "win",
		"--ref", "https://example.com/demo",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Needs clearer stakeholder framing",
		"--category", "feedback",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Concern about delivery risk",
		"--category", "concern",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Observed strong pairing session",
		"--category", "observation",
	))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Follow up on roadmap draft",
		"--category", "follow-up",
		"--ref", "https://example.com/roadmap",
	))
	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", getFirstDimensionID(t, dir),
		"--rating", "4",
	))
	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", getFirstDimensionID(t, dir),
		"--rating", "5",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "export", "alex", "--review")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "# Review Preparation: Alex Chen")
	assert.Less(t, strings.Index(stdout, "### Wins"), strings.Index(stdout, "### Feedback"))
	assert.Less(t, strings.Index(stdout, "### Feedback"), strings.Index(stdout, "### Concerns"))
	assert.Less(t, strings.Index(stdout, "### Concerns"), strings.Index(stdout, "### Observations"))
	assert.Less(t, strings.Index(stdout, "### Observations"), strings.Index(stdout, "### Follow-ups"))
	assert.Contains(t, stdout, "https://example.com/roadmap")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "export", "alex", "--review")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	noteGroups, ok := payload["note_groups"].([]any)
	require.True(t, ok)
	require.Len(t, noteGroups, 5)
	evidenceNotes, ok := payload["evidence_notes"].([]any)
	require.True(t, ok)
	require.Len(t, evidenceNotes, 2)

	_, stderr, err = runRootCmdWithOutput(dir, "export", "alex", "--handover", "--review")
	require.Error(t, err)
	assert.Contains(t, stderr, "choose one export format")
}

func TestExportCLI_AllJSONToStdoutAndFile(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "hobby", "--value", "bouldering"))
	require.NoError(t, runRootCmd(dir, "goal", "add", "alex", "--title", "Ship export backup"))
	require.NoError(t, runRootCmd(dir, "initiative", "add", "--title", "Platform redesign", "--person", "alex"))
	require.NoError(t, runRootCmd(dir, "actions", "add", "alex", "--description", "Draft export notes"))
	require.NoError(t, runRootCmd(dir, "topic", "add", "alex", "Review migration plan"))
	require.NoError(t, runRootCmd(dir, "template", "add", "--name", "backup-review", "--section", "Focus"))
	require.NoError(t, runRootCmd(dir, "template", "assign", "alex", "backup-review"))
	require.NoError(t, runRootCmd(dir, "meet", "create", "alex", "--date", "2026-04-05", "--template", "backup-review"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "export", "--all")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, float64(1), payload["version"])
	assert.NotEmpty(t, payload["exported_at"])
	assert.NotNil(t, payload["persons"])
	assert.NotNil(t, payload["goals"])
	assert.NotNil(t, payload["action_items"])
	assert.NotNil(t, payload["meeting_templates"])
	assert.NotNil(t, payload["meeting_records"])
	assert.NotNil(t, payload["onboarding_templates"])
	records, ok := payload["meeting_records"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, records)
	firstRecord, ok := records[0].(map[string]any)
	require.True(t, ok)
	assert.IsType(t, []any{}, firstRecord["template_snapshot"])

	outputPath := filepath.Join(t.TempDir(), "backup.json")
	stdout, stderr, err = runRootCmdWithOutput(dir, "export", "--all", "--output", outputPath)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Empty(t, stdout)

	filePayload := readFile(t, outputPath)
	require.NoError(t, json.Unmarshal([]byte(filePayload), &payload))
	assert.Equal(t, float64(1), payload["version"])
}

func TestExportCLI_AllRejectsConflictingFlags(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "export", "--all", "alex")
	require.Error(t, err)
	assert.Contains(t, stderr, "--all cannot be used with a person argument")

	_, stderr, err = runRootCmdWithOutput(dir, "export", "--all", "--handover")
	require.Error(t, err)
	assert.Contains(t, stderr, "--all cannot be combined with --handover or --review")

	_, stderr, err = runRootCmdWithOutput(dir, "export", "--all", "--review")
	require.Error(t, err)
	assert.Contains(t, stderr, "--all cannot be combined with --handover or --review")

	_, stderr, err = runRootCmdWithOutput(dir, "export", "--all", "--format", "md")
	require.Error(t, err)
	assert.Contains(t, stderr, "--all always exports JSON")
}

func getFirstGoalID(t *testing.T, dir string) string {
	t.Helper()
	stdout, _, err := runRootCmdWithOutput(dir, "--json", "goal", "list", "alex")
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	goals, ok := payload["goals"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, goals)
	first, ok := goals[0].(map[string]any)
	require.True(t, ok)
	id, ok := first["id"].(string)
	require.True(t, ok)
	return id
}

func getFirstInitiativeID(t *testing.T, dir string) string {
	t.Helper()
	stdout, _, err := runRootCmdWithOutput(dir, "--json", "initiative", "list")
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	groups, ok := payload["groups"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, groups)
	firstGroup, ok := groups[0].(map[string]any)
	require.True(t, ok)
	initiatives, ok := firstGroup["initiatives"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, initiatives)
	first, ok := initiatives[0].(map[string]any)
	require.True(t, ok)
	id, ok := first["id"].(string)
	require.True(t, ok)
	return id
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(content)
}
