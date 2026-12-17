package cli_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/mbell-nzl/whet/internal/cli"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPersonView_SelfAndJSONHistory(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen", "--role", "Engineer"))
	require.NoError(t, runRootCmd(dir, "person", "update", "alex", "--role", "Senior Engineer"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "person", "view", "self")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Test User", payload["name"])
	assert.Equal(t, "self", payload["relationship"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Alex Chen", payload["name"])
	history, ok := payload["history"].([]any)
	require.True(t, ok)
	require.Len(t, history, 1)
}

func TestPersonResolution_ErrorsAreRenderedForAmbiguousAndMissingNames(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Carter"))

	_, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex c")
	require.Error(t, err)
	assert.Contains(t, stderr, "Ambiguous person reference")
	assert.Contains(t, stderr, "Alex Carter")
	assert.Contains(t, stderr, "Alex Chen")

	_, stderr, err = runRootCmdWithOutput(dir, "person", "view", "Alixe")
	require.Error(t, err)
	assert.Contains(t, stderr, "No person matched")
	assert.Contains(t, stderr, "Alex Chen")
}

func TestPersonUpdate_UsesPartialResolutionAndPersistsChanges(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Sam Torres", "--relationship", "report"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"person", "update", "sam",
		"--role", "Senior Engineer",
		"--level", "IC4",
		"--relationship", "peer",
		"--next-meeting", "2026-04-15",
		"--meeting-cadence", "fortnightly",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Person updated: Sam Torres\n", stdout)

	stdout, _, err = runRootCmdWithOutput(dir, "--json", "person", "view", "sam")
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "peer", payload["relationship"])
	assert.Equal(t, "Senior Engineer", payload["role"])
	assert.Equal(t, "IC4", payload["level"])
	assert.Equal(t, float64(14), payload["meeting_cadence_days"])
}

func TestPersonArchive_RefusesSelfAndArchivesOthers(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err := runRootCmdWithOutput(dir, "person", "archive", "self")
	require.Error(t, err)
	assert.Contains(t, stderr, "self")

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "archive", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Person archived: Alex Chen\n", stdout)

	stdout, _, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "inactive", payload["status"])
}

func TestPersonView_IncludesPersonalContextInHumanAndJSONOutput(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "hobby", "--value", "bouldering"))
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "birthday", "--value", "04-15"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Personal Context:")
	assert.Contains(t, stdout, "Birthday: 04-15")
	assert.Contains(t, stdout, "hobby:")
	assert.Contains(t, stdout, "- bouldering")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	personalContext, ok := payload["personal_context"].(map[string]any)
	require.True(t, ok)
	birthday, ok := personalContext["birthday"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(4), birthday["month"])
	assert.Equal(t, float64(15), birthday["day"])
	entries, ok := personalContext["entries"].([]any)
	require.True(t, ok)
	require.Len(t, entries, 1)
}

func TestPersonView_IncludesRecentNotesTimeline(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "note", "add", "--person", "alex", "--content", "First observation"))
	require.NoError(t, runRootCmd(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Second observation",
		"--category", "feedback",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Recent Notes:")
	assert.Contains(t, stdout, "Second observation")
	assert.True(t, strings.Index(stdout, "Second observation") < strings.Index(stdout, "First observation"))

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	recentNotes, ok := payload["recent_notes"].([]any)
	require.True(t, ok)
	require.Len(t, recentNotes, 2)
}

func initPersonDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	cmd := cli.NewRootCmd()
	cmd.SetOut(new(bytes.Buffer))
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetArgs([]string{"--data-dir", dir, "init", "--name", "Test User"})
	require.NoError(t, cmd.Execute())

	return dir
}

func runRootCmd(dir string, args ...string) error {
	_, _, err := runRootCmdWithOutput(dir, args...)
	return err
}

func runRootCmdWithOutput(dir string, args ...string) (string, string, error) {
	cmd := cli.NewRootCmd()
	outBuf := new(bytes.Buffer)
	errBuf := new(bytes.Buffer)
	cmd.SetOut(outBuf)
	cmd.SetErr(errBuf)
	cmd.SetArgs(append([]string{"--data-dir", dir}, args...))

	err := cmd.Execute()
	return outBuf.String(), errBuf.String(), err
}
