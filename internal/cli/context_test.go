package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestContextAddListAndRemove(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	stdout, stderr, err := runRootCmdWithOutput(dir, "context", "add", "alex", "--key", "hobby", "--value", "bouldering")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Context added: Alex Chen hobby = bouldering\n", stdout)
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "hobby", "--value", "running"))
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "birthday", "--value", "1989-04-15"))

	stdout, stderr, err = runRootCmdWithOutput(dir, "context", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Personal Context for Alex Chen:")
	assert.Contains(t, stdout, "Birthday: 1989-04-15")
	assert.Contains(t, stdout, "hobby:")
	assert.Contains(t, stdout, "- bouldering")
	assert.Contains(t, stdout, "- running")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "context", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Alex Chen", payload["name"])
	personalContext, ok := payload["personal_context"].(map[string]any)
	require.True(t, ok)
	birthday, ok := personalContext["birthday"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(4), birthday["month"])
	assert.Equal(t, float64(15), birthday["day"])
	assert.Equal(t, float64(1989), birthday["year"])
	entries, ok := personalContext["entries"].([]any)
	require.True(t, ok)
	require.Len(t, entries, 1)

	stdout, stderr, err = runRootCmdWithOutput(dir, "context", "remove", "alex", "--key", "hobby", "--value", "bouldering")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Context removed: Alex Chen hobby = bouldering\n", stdout)

	stdout, _, err = runRootCmdWithOutput(dir, "--json", "context", "list", "alex")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	personalContext = payload["personal_context"].(map[string]any)
	entries = personalContext["entries"].([]any)
	values := entries[0].(map[string]any)["values"].([]any)
	assert.Equal(t, []any{"running"}, values)
}

func TestContextAdd_RejectsInvalidBirthday(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err := runRootCmdWithOutput(dir, "context", "add", "alex", "--key", "birthday", "--value", "2025-02-30")
	require.Error(t, err)
	assert.Contains(t, stderr, "MM-DD or YYYY-MM-DD")
}

func TestContextCommands_ResolveSelf(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "context", "add", "self", "--key", "hobby", "--value", "gardening")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	stdout, _, err := runRootCmdWithOutput(dir, "--json", "context", "list", "self")
	require.NoError(t, err)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	assert.Equal(t, "Test User", payload["name"])
}

func TestContextList_BirthdayFormattedViaRenderer(t *testing.T) {
	dir := initPersonDataDir(t)
	// Use a non-default date format to confirm renderer.FormatDate is used for birthday
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")

	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "context", "add", "alex", "--key", "birthday", "--value", "1989-04-15"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "context", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Birthday must be formatted via renderer (02 Jan 2006 format)
	assert.Contains(t, stdout, "15 Apr 1989")
	// Must NOT contain raw ISO format
	assert.NotContains(t, stdout, "1989-04-15")
}

func TestContextList_EmptyState_ShowsActionableHint(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "context", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Empty context state should show an actionable hint, not "None recorded."
	assert.NotContains(t, stdout, "None recorded.")
	assert.Contains(t, stdout, "whet context add")
}
