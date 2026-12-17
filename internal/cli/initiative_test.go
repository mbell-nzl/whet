package cli_test

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInitiativeAdd_CreatesActiveInitiativeWithPersons(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Payments migration",
		"--person", "alex",
		"--person", "jordan",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.Equal(t, "Payments migration", result["title"])
	assert.Equal(t, "active", result["status"])

	persons, ok := result["persons"].([]any)
	require.True(t, ok)
	assert.Len(t, persons, 2)

	ids, ok := result["id"].(string)
	require.True(t, ok)
	assert.NotEmpty(t, ids)
}

func TestInitiativeAdd_AcceptsSelf(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "My Initiative",
		"--person", "self",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.Equal(t, "My Initiative", result["title"])
	persons, ok := result["persons"].([]any)
	require.True(t, ok)
	assert.Len(t, persons, 1)
}

func TestInitiativeAdd_MissingTitle_ReturnsError(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err := runRootCmdWithOutput(dir,
		"initiative", "add",
		"--person", "alex",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "title is required")
}

func TestInitiativeAdd_MissingPerson_ReturnsError(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"initiative", "add",
		"--title", "No person",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "at least one person is required")
}

func TestInitiativeList_GroupedByStatus(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Initiative A",
		"--person", "alex",
	))
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Initiative B",
		"--person", "jordan",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Initiative A")
	assert.Contains(t, stdout, "Initiative B")
}

func TestInitiativeList_FilterByPerson(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Alex Only",
		"--person", "alex",
	))
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Jordan Only",
		"--person", "jordan",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Alex Only")
	assert.NotContains(t, stdout, "Jordan Only")
}

func TestInitiativeList_JSONOutput(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Test Initiative",
		"--person", "alex",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	groups, ok := result["groups"].([]any)
	require.True(t, ok)
	require.Len(t, groups, 1)
}

func TestInitiativeView_HumanOutputSupportsShortAndFullIDs(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Payments migration",
		"--description", "Migrate payments without truncating this body.",
		"--start-date", "2026-04-01",
		"--person", "alex",
		"--person", "jordan",
	)
	require.NoError(t, err)
	initiativeID := decodeInitiativeID(t, stdout)
	require.NoError(t, runRootCmd(dir,
		"initiative", "status", initiativeID,
		"--status", "completed",
		"--end-date", "2026-04-15",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "view", initiativeID[:8])
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.True(t, strings.HasPrefix(stdout, display.PadRight("ID:", 11)+" "+initiativeID+"\n"))
	assert.Contains(t, stdout, "Title:      Payments migration")
	assert.Contains(t, stdout, "Status:     [completed]")
	assert.Contains(t, stdout, "Start:      01 Apr 2026")
	assert.Contains(t, stdout, "End:        15 Apr 2026")
	assert.Contains(t, stdout, "Persons:    Alex Chen, Jordan Kim")
	assert.Contains(t, stdout, "Created:    ")
	assert.Contains(t, stdout, "Updated:    ")
	assert.Contains(t, stdout, "\n\nMigrate payments without truncating this body.\n")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)

	fullStdout, fullStderr, err := runRootCmdWithOutput(dir, "initiative", "view", initiativeID)
	require.NoError(t, err)
	assert.Empty(t, fullStderr)
	assert.Equal(t, stdout, fullStdout)
}

func TestInitiativeView_JSONMatchesExistingInitiativeShape(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	createdJSON, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Payments migration",
		"--description", "Drive rollout",
		"--start-date", "2026-04-01",
		"--person", "alex",
	)
	require.NoError(t, err)
	initiativeID := decodeInitiativeID(t, createdJSON)

	viewJSON, stderr, err := runRootCmdWithOutput(dir, "--json", "initiative", "view", initiativeID[:8])
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.JSONEq(t, createdJSON, viewJSON)
}

func TestInitiativeView_OptionalFieldsOmitted(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "No extras",
		"--person", "alex",
	)
	require.NoError(t, err)
	initiativeID := decodeInitiativeID(t, stdout)

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "view", initiativeID[:8])
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.NotContains(t, stdout, "Start:")
	assert.NotContains(t, stdout, "End:")
	assert.NotContains(t, stdout, "\n\n")
	assert.Contains(t, stdout, "Persons:    Alex Chen")

	seedInitiativeForView(t, dir, "650e8400-e29b-41d4-a716-446655440000", "Unlinked", "active")
	stdout, stderr, err = runRootCmdWithOutput(dir, "initiative", "view", "650e8400")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.NotContains(t, stdout, "Persons:")
}

func TestInitiativeView_ErrorsAreRendered(t *testing.T) {
	dir := initPersonDataDir(t)
	seedInitiativeForView(t, dir, "550e8400-e29b-41d4-a716-446655440000", "Payments migration", "active")
	seedInitiativeForView(t, dir, "550e8400-e29b-41d4-a716-446655440001", "Platform migration", "paused")

	_, stderr, err := runRootCmdWithOutput(dir, "initiative", "view", "missing")
	require.Error(t, err)
	assert.Contains(t, stderr, "initiative \"missing\" was not found")
	assert.Contains(t, stderr, "whet initiative list")

	_, stderr, err = runRootCmdWithOutput(dir, "initiative", "view", "550e8400")
	require.Error(t, err)
	assert.Contains(t, stderr, "initiative id prefix \"550e8400\" is ambiguous")
	assert.Contains(t, stderr, "[550e8400] Payments migration (active)")
	assert.Contains(t, stderr, "[550e8400] Platform migration (paused)")
}

func TestInitiativeView_ASCIIAndColorDisabledDegradesCleanly(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Plain output",
		"--person", "alex",
	)
	require.NoError(t, err)
	initiativeID := decodeInitiativeID(t, stdout)

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "view", initiativeID[:1])
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Status:     [active]")
	assert.Contains(t, stdout, "Persons:    Alex Chen")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestInitiativeStatus_UpdatesStatusAndEndDate(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	// Create initiative and get its ID
	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Migration",
		"--person", "alex",
	)
	require.NoError(t, err)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	initiativeID, ok := created["id"].(string)
	require.True(t, ok)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "status", initiativeID,
		"--status", "completed",
		"--end-date", "2026-04-01",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var updated map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &updated))
	assert.Equal(t, "completed", updated["status"])
	assert.Equal(t, "2026-04-01", updated["end_date"])
}

func TestInitiativeStatus_InvalidStatus_ReturnsError(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Migration",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	initiativeID := created["id"].(string)

	_, stderr, err := runRootCmdWithOutput(dir,
		"initiative", "status", initiativeID,
		"--status", "bogus",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "invalid status")
}

func TestInitiativeLink_AddsPersonWithoutDuplication(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Plan",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	initiativeID := created["id"].(string)

	// Link jordan
	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "link", initiativeID, "jordan",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var linked map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &linked))
	persons, ok := linked["persons"].([]any)
	require.True(t, ok)
	assert.Len(t, persons, 2)

	// Link jordan again - should not duplicate
	stdout, stderr, err = runRootCmdWithOutput(dir,
		"--json", "initiative", "link", initiativeID, "jordan",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	require.NoError(t, json.Unmarshal([]byte(stdout), &linked))
	persons = linked["persons"].([]any)
	assert.Len(t, persons, 2)
}

func TestInitiativeCLI_HumanOutputShowsShortIDAndShortIDCommandsWork(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Payments migration",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	initiativeID := created["id"].(string)
	shortID := initiativeID[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, shortID)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"initiative", "status", shortID,
		"--status", "completed",
		"--end-date", "2026-04-01",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Initiative status updated: "+shortID+" [completed]\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir, "initiative", "link", shortID, "jordan")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Jordan Kim linked to Payments migration\n", stdout)
}

func TestNoteAdd_LinkedToInitiative(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Jordan Kim"))

	// Create initiative with two people
	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Payments migration",
		"--person", "alex",
		"--person", "jordan",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	initiativeID := created["id"].(string)

	// Add note linked to initiative
	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json", "note", "add",
		"--initiative", initiativeID,
		"--content", "Architecture decision captured",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var noteResult map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &noteResult))
	noteID, ok := noteResult["id"].(string)
	require.True(t, ok)
	assert.NotEmpty(t, noteID)

	// Note appears in both person listings
	stdout, _, err = runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "alex")
	require.NoError(t, err)
	var alexNotes map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &alexNotes))
	notes := alexNotes["notes"].([]any)
	assert.Len(t, notes, 1)

	stdout, _, err = runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "jordan")
	require.NoError(t, err)
	var jordanNotes map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &jordanNotes))
	notes = jordanNotes["notes"].([]any)
	assert.Len(t, notes, 1)
}

func TestNoteAdd_RequiresPersonOrInitiative(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"note", "add",
		"--content", "No association",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "person or initiative is required")
}

func TestPersonView_IncludesInitiativesGroupedByStatus(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	// Add active initiative
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Active Plan",
		"--person", "alex",
	))

	// Add completed initiative
	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Done Plan",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	initiativeID := created["id"].(string)

	require.NoError(t, runRootCmd(dir,
		"initiative", "status", initiativeID,
		"--status", "completed",
	))

	// Human output
	stdout, stderr, err := runRootCmdWithOutput(dir, "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Initiatives:")
	assert.Contains(t, stdout, "Active Plan")
	assert.Contains(t, stdout, "Done Plan")

	// JSON output
	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "person", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &payload))
	initiatives, ok := payload["initiatives"].([]any)
	require.True(t, ok)
	assert.Len(t, initiatives, 2)

	var statuses []string
	for _, group := range initiatives {
		g := group.(map[string]any)
		statuses = append(statuses, g["status"].(string))
	}
	assert.Contains(t, statuses, "active")
	assert.Contains(t, statuses, "completed")
}

func TestInitiativeList_HumanOutputGroupedByStatus(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Active Initiative",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	id1 := created["id"].(string)

	require.NoError(t, runRootCmd(dir,
		"initiative", "status", id1,
		"--status", "completed",
		"--end-date", "2026-04-01",
	))
	require.NoError(t, runRootCmd(dir,
		"initiative", "add",
		"--title", "Still Active",
		"--person", "alex",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Should contain both status headers and both titles
	assert.Contains(t, strings.ToLower(stdout), "active")
	assert.Contains(t, stdout, "Active Initiative")
	assert.Contains(t, stdout, "Still Active")
	assert.Contains(t, stdout, "ended 2026-04-01")
}

func TestInitiativeList_Empty_ShowsActionableHint(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "● No initiatives. Create one: whet initiative add --title \"...\" --person <person>\n", stdout)
}

func TestInitiativeList_PolishedGroupHeaderAndShortIDRow(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	// Create an active initiative and get its ID
	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "My Test Initiative",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	id := created["id"].(string)
	sid := id[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Group header must be uppercase without square brackets (§3.1)
	assert.Contains(t, stdout, "ACTIVE")
	assert.NotContains(t, stdout, "[ACTIVE]")

	// Row must contain short-ID in [shortID] bracket format
	assert.Contains(t, stdout, "["+sid+"]")
	assert.Contains(t, stdout, "My Test Initiative")
}

func TestInitiativeList_EndDateFormattedViaRenderer(t *testing.T) {
	dir := initPersonDataDir(t)
	// Use a non-default date format to confirm renderer.FormatDate is used
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")

	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir,
		"--json", "initiative", "add",
		"--title", "Finished Work",
		"--person", "alex",
	)
	require.NoError(t, err)
	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	id := created["id"].(string)

	require.NoError(t, runRootCmd(dir,
		"initiative", "status", id,
		"--status", "completed",
		"--end-date", "2026-04-15",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "initiative", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	// Date formatted via renderer (02 Jan 2006 format) — not raw ISO
	assert.Contains(t, stdout, "15 Apr 2026")
	assert.NotContains(t, stdout, "2026-04-15")
}

func decodeInitiativeID(t *testing.T, raw string) string {
	t.Helper()

	var payload map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &payload))
	id, ok := payload["id"].(string)
	require.True(t, ok)
	return id
}

func seedInitiativeForView(t *testing.T, dir, id, title, status string) {
	t.Helper()

	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()

	repo := db.NewInitiativeRepository(conn)
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	require.NoError(t, repo.InsertInitiative(context.Background(), &db.Initiative{
		ID:        id,
		Title:     title,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}))
}
