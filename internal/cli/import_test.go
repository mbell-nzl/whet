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

func TestImportCLI_NotesImportsMarkdownFile(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	importPath := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(importPath, []byte(strings.TrimSpace(`
## 2025-03-15
- Strong customer demo

Paragraph follow-up.
`)), 0o644))

	stdout, stderr, err := runRootCmdWithOutput(dir, "import", "notes", "alex", "--from", importPath)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Imported 2 notes for Alex Chen from "+importPath)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	notes, ok := payload["notes"].([]any)
	require.True(t, ok)
	require.Len(t, notes, 2)

	first, ok := notes[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "private", first["visibility"])
	assert.Equal(t, "observation", first["category"])
	assert.True(t, strings.HasPrefix(first["created_at"].(string), "2025-03-15T"))
}

func TestImportCLI_NotesDryRunJSONShowsWarningsWithoutWriting(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	importPath := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(importPath, []byte(strings.TrimSpace(`
## Someday
- Follow up on launch notes
`)), 0o644))

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"--json", "import", "notes", "alex",
		"--from", importPath,
		"--dry-run",
	)
	require.NoError(t, err)
	assert.Contains(t, stderr, "\u26a0 Warning:")
	assert.NotContains(t, stderr, "\x1b[")

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, true, payload["dry_run"])
	assert.Equal(t, float64(1), payload["note_count"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var notesPayload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &notesPayload))
	notes, ok := notesPayload["notes"].([]any)
	require.True(t, ok)
	assert.Empty(t, notes)
}

func TestImportCLI_NotesDryRunHumanUsesRendererDates(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	importPath := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(importPath, []byte(strings.TrimSpace(`
## 2025-03-15
- Strong customer demo
`)), 0o644))

	stdout, stderr, err := runRootCmdWithOutput(
		dir,
		"import", "notes", "alex",
		"--from", importPath,
		"--dry-run",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Would import 1 notes for Alex Chen from "+importPath)
	assert.Contains(t, stdout, "- 15 Mar 2025 Strong customer demo")
	assert.NotContains(t, stdout, "- 2025-03-15 Strong customer demo")
}

func TestImportCLI_NotesErrorsForUnknownPersonAndUnreadableFile(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "import", "notes", "alex", "--from", "missing.md")
	require.Error(t, err)
	assert.Contains(t, stderr, "read import file")

	importPath := filepath.Join(t.TempDir(), "notes.md")
	require.NoError(t, os.WriteFile(importPath, []byte("## 2025-03-15\n- Note"), 0o644))

	_, stderr, err = runRootCmdWithOutput(dir, "import", "notes", "alex", "--from", importPath)
	require.Error(t, err)
	assert.Contains(t, stderr, "No person matched")
}

func TestImportCLI_JSONBackupImportAndDryRun(t *testing.T) {
	sourceDir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(sourceDir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(sourceDir, "goal", "add", "alex", "--title", "Ship import path"))
	require.NoError(t, runRootCmd(sourceDir, "note", "add", "--person", "alex", "--content", "Portable backup note"))

	backupPath := filepath.Join(t.TempDir(), "backup.json")
	_, _, err := runRootCmdWithOutput(sourceDir, "export", "--all", "--output", backupPath)
	require.NoError(t, err)

	dryRunDir := initPersonDataDir(t)
	stdout, stderr, err := runRootCmdWithOutput(dryRunDir, "--json", "import", "--from", backupPath, "--dry-run")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var dryRunPayload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dryRunPayload))
	assert.Equal(t, true, dryRunPayload["dry_run"])
	counts, ok := dryRunPayload["counts"].(map[string]any)
	require.True(t, ok)
	persons, ok := counts["persons"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(1), persons["inserted"])
	assert.Equal(t, float64(1), persons["skipped"])

	_, stderr, err = runRootCmdWithOutput(dryRunDir, "person", "view", "alex")
	require.Error(t, err)
	assert.Contains(t, stderr, "No person matched")

	targetDir := initPersonDataDir(t)
	stdout, stderr, err = runRootCmdWithOutput(targetDir, "import", "--from", backupPath, "--conflict", "overwrite")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Import complete")
	assert.Contains(t, stdout, "persons:")
	assert.Contains(t, stdout, "goals:")

	stdout, stderr, err = runRootCmdWithOutput(targetDir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	var personPayload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &personPayload))
	assert.Equal(t, "Alex Chen", personPayload["name"])
}

func TestImportCLI_JSONBackupErrorsForConflictAndInvalidJSON(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "import", "--from", "missing.json")
	require.Error(t, err)
	assert.Contains(t, stderr, "read import file")

	importPath := filepath.Join(t.TempDir(), "backup.json")
	require.NoError(t, os.WriteFile(importPath, []byte(`{"version":2}`), 0o644))

	_, stderr, err = runRootCmdWithOutput(dir, "import", "--from", importPath, "--conflict", "replace")
	require.Error(t, err)
	assert.Contains(t, stderr, "invalid --conflict")

	_, stderr, err = runRootCmdWithOutput(dir, "import", "--from", importPath)
	require.Error(t, err)
	assert.Contains(t, stderr, "unsupported import version")
}
