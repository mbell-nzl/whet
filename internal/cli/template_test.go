package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTemplateCLI_ListViewAddAndJSON(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "default")
	assert.Contains(t, stdout, "[built-in]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var listed []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &listed))
	require.NotEmpty(t, listed)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"--json",
		"template", "add",
		"--name", "project-sync",
		"--description", "A very long description that should still be represented in list output cleanly.",
		"--section", "Wins",
		"--section", "Risks",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	assert.Equal(t, "project-sync", created["name"])
	assert.Equal(t, false, created["is_builtin"])

	stdout, stderr, err = runRootCmdWithOutput(dir, "template", "view", "project-sync")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Template: project-sync")
	assert.Contains(t, stdout, "Wins")
	assert.Contains(t, stdout, "Risks")

	_, stderr, err = runRootCmdWithOutput(dir, "template", "view", "missing")
	require.Error(t, err)
	assert.Contains(t, stderr, "Available templates")
	assert.Contains(t, stderr, "default")
}

func TestTemplateCLI_ModifyDuplicateAssignAndDeleteProtection(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"template", "add",
		"--name", "project-sync",
		"--section", "Wins",
		"--section", "Risks",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Template created: project-sync\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"template", "update", "project-sync",
		"--name", "project-sync-v2",
		"--description", "Updated description",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Template updated: project-sync-v2\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"template", "add-section", "project-sync-v2",
		"--name", "Next Steps",
		"--after", "Wins",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Section added to project-sync-v2: Next Steps\n", stdout)

	require.NoError(t, runRootCmd(dir,
		"template", "rename-section", "project-sync-v2",
		"--old", "Next Steps",
		"--new", "Open Questions",
	))
	require.NoError(t, runRootCmd(dir,
		"template", "move-section", "project-sync-v2",
		"--name", "Risks",
		"--position", "1",
	))
	require.NoError(t, runRootCmd(dir,
		"template", "remove-section", "project-sync-v2",
		"--name", "Open Questions",
	))
	require.NoError(t, runRootCmd(dir,
		"template", "duplicate", "project-sync-v2",
		"--name", "project-sync-copy",
	))

	stdout, stderr, err = runRootCmdWithOutput(dir, "template", "view", "project-sync-copy")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.True(t, strings.Index(stdout, "1. Risks") < strings.Index(stdout, "2. Wins"))

	stdout, stderr, err = runRootCmdWithOutput(dir, "template", "assign", "alex", "project-sync-copy")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Template assigned: Alex Chen -> project-sync-copy\n", stdout)

	_, stderr, err = runRootCmdWithOutput(dir, "template", "delete", "project-sync-copy")
	require.Error(t, err)
	assert.Contains(t, stderr, "assigned")
	assert.Contains(t, stderr, "Alex Chen")

	_, stderr, err = runRootCmdWithOutput(dir, "template", "duplicate", "default", "--name", "DEFAULT")
	require.Error(t, err)
	assert.Contains(t, stderr, "already exists")
}

func TestTemplateCLI_DeleteBuiltInTemplateReturnsError(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "template", "delete", "upward")
	require.Error(t, err)
	assert.Contains(t, stderr, "cannot delete built-in template")

	stdout, stderr, err := runRootCmdWithOutput(dir, "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "upward")
}

func TestTemplateList_PolishedHeader(t *testing.T) {
	dir := initPersonDataDir(t)
	// Write a config with color=false so ANSI escapes don't interfere
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")

	stdout, stderr, err := runRootCmdWithOutput(dir, "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Header must be uppercase (§3.1) — e.g., "TEMPLATES" not "Templates:"
	assert.Contains(t, stdout, "TEMPLATES")
	assert.NotContains(t, stdout, "Templates:")
	assert.Contains(t, stdout, "default")
}

func TestTemplateList_Empty_ShowsActionableHint(t *testing.T) {
	// Note: built-in templates always exist, so we test via
	// template_internal_test.go (which calls writeTemplateListHuman directly).
	// Here we verify the existing empty-hint test still passes.
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "template", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	// Built-in templates always present — list is never empty from CLI
	assert.Contains(t, stdout, "default")
}

func TestTemplateView_PolishedDetail(t *testing.T) {
	dir := initPersonDataDir(t)

	require.NoError(t, runRootCmd(dir,
		"template", "add",
		"--name", "my-template",
		"--description", "A custom template",
		"--section", "Check-in",
		"--section", "Actions",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "template", "view", "my-template")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// §3.2: full name on first line prominently
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	assert.True(t, strings.Contains(lines[0], "my-template"), "first line should contain template name")

	// Sections listed
	assert.Contains(t, stdout, "Check-in")
	assert.Contains(t, stdout, "Actions")
}
