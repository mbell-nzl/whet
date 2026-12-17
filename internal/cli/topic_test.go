package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTopicCLI_AddListRaiseDeferAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "topic", "add", "alex", "Ask about roadmap")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	firstID := created["id"].(string)
	firstShortID := firstID[:8]
	assert.Equal(t, "open", created["status"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "topic", "add", "alex", "Follow up on staffing")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	secondID := created["id"].(string)
	secondShortID := secondID[:8]

	stdout, stderr, err = runRootCmdWithOutput(dir, "topic", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Topics for Alex Chen:")
	assert.Contains(t, stdout, firstShortID)
	assert.Contains(t, stdout, secondShortID)
	assert.True(t, strings.Index(stdout, "Ask about roadmap") < strings.Index(stdout, "Follow up on staffing"))

	stdout, stderr, err = runRootCmdWithOutput(dir, "topic", "defer", secondShortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Topic marked deferred: Follow up on staffing\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "topic", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "[deferred]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "topic", "raise", firstShortID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Topic marked raised: Ask about roadmap\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "topic", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var items []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &items))
	require.Len(t, items, 1)
	assert.Equal(t, secondID, items[0]["id"])
	assert.Equal(t, "deferred", items[0]["status"])
}

func TestTopicCLI_UsesPersonResolverAndShowsTopicErrors(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Carter"))

	_, stderr, err := runRootCmdWithOutput(dir, "topic", "list", "alex")
	require.Error(t, err)
	assert.Contains(t, stderr, "Ambiguous person reference")
	assert.Contains(t, stderr, "Alex Chen")
	assert.Contains(t, stderr, "Alex Carter")

	_, stderr, err = runRootCmdWithOutput(dir, "topic", "add", "Alixe", "Ask about roadmap")
	require.Error(t, err)
	assert.Contains(t, stderr, "No person matched")
	assert.Contains(t, stderr, "Alex Chen")

	_, stderr, err = runRootCmdWithOutput(dir, "topic", "raise", "missing")
	require.Error(t, err)
	assert.Contains(t, stderr, "topic")
}

func TestTopicCLI_ListEmpty_ShowsActionableHint(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "topic", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Topics for Alex Chen:")
	assert.Contains(t, stdout, "● No topics for Alex Chen. Add one: whet topic add \"Alex Chen\" \"...\"")
}

func TestTopicCLI_ListUsesRendererFormatDate(t *testing.T) {
	dir := initPersonDataDir(t)
	// Use a non-default date format to confirm renderer.FormatDate is used
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")

	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "topic", "add", "alex", "Ask about roadmap"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "topic", "list", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Date must be formatted via renderer — not raw YYYY-MM-DD ISO
	assert.NotRegexp(t, `\d{4}-\d{2}-\d{2}`, stdout)
	assert.Contains(t, stdout, "Ask about roadmap")
}
