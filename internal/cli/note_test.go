package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/config"
	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoteCLI_AddListViewAndSearchJSON(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json", "note", "add",
		"--person", "alex",
		"--content", "Strong launch leadership",
		"--category", "follow-up",
		"--visibility", "shareable",
		"--labels", "promo, q2 , launch",
		"--ref", "https://example.com/a",
		"--ref", "https://example.com/b",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	assert.Equal(t, "Alex Chen", created["person_name"])
	assert.Equal(t, "follow-up", created["category"])
	assert.Equal(t, "shareable", created["visibility"])
	assert.Equal(t, []any{"promo", "q2", "launch"}, created["labels"])
	assert.Equal(t, []any{"https://example.com/a", "https://example.com/b"}, created["references"])
	noteID, ok := created["id"].(string)
	require.True(t, ok)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "note", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var listed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &listed))
	assert.Equal(t, "Alex Chen", listed["person_name"])
	notes, ok := listed["notes"].([]any)
	require.True(t, ok)
	require.Len(t, notes, 1)

	stdout, stderr, err = runRootCmdWithOutput(dir, "--json", "note", "view", noteID[:8])
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var viewed map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &viewed))
	assert.Equal(t, noteID, viewed["id"])
	assert.Equal(t, []any{"promo", "q2", "launch"}, viewed["labels"])
	assert.Equal(t, []any{"https://example.com/a", "https://example.com/b"}, viewed["references"])
	assert.NotContains(t, viewed, "person_id")
	assert.NotContains(t, viewed, "person_name")

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"--json", "note", "search", "launch",
		"--person", "alex",
		"--label", "promo",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var searchResult map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &searchResult))
	filters, ok := searchResult["filters"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "launch", filters["query"])
	assert.Equal(t, "Alex Chen", filters["person_name"])
	assert.Equal(t, "promo", filters["label"])
	notes, ok = searchResult["notes"].([]any)
	require.True(t, ok)
	require.Len(t, notes, 1)
}

func TestNoteCLI_ListUsesPolishedRowsAndDateFormatting(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	now := time.Now().UTC()
	recent := addNoteForTest(t, dir, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Recent progress note",
		Category:   "follow-up",
		Visibility: "shareable",
		CreatedAt:  timePtr(now.AddDate(0, 0, -1)),
		Labels:     []string{"promo"},
		References: []string{"https://example.com/recent"},
	})
	older := addNoteForTest(t, dir, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Older coaching note",
		Category:   "observation",
		Visibility: "private",
		CreatedAt:  timePtr(now.AddDate(0, 0, -21)),
	})
	expectedOlderDate := regexp.QuoteMeta(now.AddDate(0, 0, -21).Format("02 Jan 2006"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "note", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Notes for Alex Chen:")
	assertLineMatches(
		t,
		stdout,
		"Recent progress note",
		`^- \[[[:xdigit:]]{8}\]\s+yesterday\s+\[shareable\]\s+\[follow-up\]\s+Recent progress note$`,
	)
	assertLineMatches(
		t,
		stdout,
		"Older coaching note",
		`^- \[[[:xdigit:]]{8}\]\s+`+expectedOlderDate+`\s+\[private\]\s+\[observation\]\s+Older coaching note$`,
	)
	assert.True(t, strings.Index(stdout, recent.Content) < strings.Index(stdout, older.Content))
	assert.Contains(t, stdout, "["+recent.ID[:8]+"]")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestNoteCLI_ViewUsesPolishedDetailLayout(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	now := time.Now().UTC()
	note := addNoteForTest(t, dir, core.AddNoteInput{
		PersonRef:  "alex",
		Content:    "Line one of the note.\nLine two stays intact.",
		Category:   "feedback",
		Visibility: "shareable",
		Labels:     []string{"promo", "q2"},
		References: []string{"https://example.com/a", "https://example.com/b"},
		CreatedAt:  timePtr(now.AddDate(0, 0, -1)),
	})

	stdout, stderr, err := runRootCmdWithOutput(dir, "note", "view", note.ID[:8])
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.True(t, strings.HasPrefix(stdout, display.PadRight("ID:", 12)+" "+note.ID+"\n"))
	assert.Contains(t, stdout, display.PadRight("Person:", 12)+" Alex Chen")
	assert.Contains(
		t,
		stdout,
		display.PadRight("Created:", 12)+" "+now.AddDate(0, 0, -1).Format("2006-01-02")+" [yesterday]",
	)
	assert.Contains(t, stdout, display.PadRight("Visibility:", 12)+" shareable")
	assert.Contains(t, stdout, display.PadRight("Category:", 12)+" feedback")
	assert.Contains(t, stdout, display.PadRight("Labels:", 12)+" promo, q2")
	assert.Contains(t, stdout, display.PadRight("References:", 12)+" https://example.com/a")
	assert.Contains(t, stdout, display.PadRight("", 12)+" https://example.com/b")
	assert.Contains(t, stdout, "\n\nLine one of the note.\nLine two stays intact.\n")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestNoteCLI_SearchUsesPolishedRowsAndCompactFilterSummary(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Carter"))

	now := time.Now().UTC()
	note := addNoteForTest(t, dir, core.AddNoteInput{
		PersonRef:  "alex chen",
		Content:    "Launch prep is back on track",
		Category:   "win",
		Visibility: "shareable",
		Labels:     []string{"promo"},
		References: []string{"https://example.com/launch"},
		CreatedAt:  timePtr(now.AddDate(0, 0, -1)),
	})
	addNoteForTest(t, dir, core.AddNoteInput{
		PersonRef: "self",
		Content:   "Launch deck needs edits",
		Labels:    []string{"draft"},
		CreatedAt: timePtr(now.AddDate(0, 0, -30)),
	})

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"note", "search", "launch",
		"--person", "alex chen",
		"--label", "promo",
		"--category", "win",
		"--visibility", "shareable",
		"--from", "2026-01-01",
		"--to", "2026-12-31",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Search filters:")
	assert.Contains(
		t,
		stdout,
		`query="launch", person=Alex Chen, label=promo, category=win, visibility=shareable, from=01 Jan 2026, to=31 Dec 2026`,
	)
	assertLineMatches(
		t,
		stdout,
		note.Content,
		`^- \[[[:xdigit:]]{8}\]\s+yesterday\s+\[shareable\]\s+\[win\]\s+Launch prep is back on track$`,
	)
	assert.NotContains(t, stdout, "[1 refs]")
	assert.Contains(t, stdout, "["+note.ID[:8]+"]")

	stdout, stderr, err = runRootCmdWithOutput(dir, "note", "search", "missing-term")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "No notes matched.")

	_, stderr, err = runRootCmdWithOutput(dir, "note", "search", "--person", "alex")
	require.Error(t, err)
	assert.Contains(t, stderr, "Ambiguous person reference")
}

func TestNoteCLI_ListEmpty_ShowsActionableHint(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "note", "list", "--person", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(
		t,
		"Notes for Alex Chen:\n[-] No notes for Alex Chen. Add one: whet note add \"Alex Chen\" ...\n",
		stdout,
	)
}

func TestNoteAdd_HumanConfirmationIncludesPersonAndCategory(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"note", "add",
		"--person", "alex",
		"--content", "Strong launch leadership",
		"--category", "win",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Note added for Alex Chen [win]\n", stdout)
}

func TestWriteNoteListHuman_RenderPaths(t *testing.T) {
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	cmd, out := newNoteRenderCmd(renderer)
	view := &core.PersonNotesView{
		Person: testPersonRecordView(&db.Person{Name: "Alex Chen"}),
		Notes: testNoteRecordViews([]*db.Note{
			{
				ID:         "a1b2c3d4-1111-2222-3333-444455556666",
				Content:    "Recent progress note",
				Category:   "follow_up",
				Visibility: "shareable",
				CreatedAt:  now.AddDate(0, 0, -1),
			},
			{
				ID:         "b2c3d4e5-1111-2222-3333-444455556666",
				Content:    "Older coaching note",
				Category:   "observation",
				Visibility: "private",
				CreatedAt:  now.AddDate(0, 0, -21),
			},
		}),
	}

	require.NoError(t, writeNoteListHuman(cmd, view, renderer, now))
	output := out.String()
	plain := stripANSI(output)

	assert.Contains(t, output, renderer.ColorCode("header"))
	assert.Contains(t, output, renderer.ColorCode("label"))
	assert.Contains(t, plain, "Notes for Alex Chen:")
	assertLineMatches(
		t,
		plain,
		"Recent progress note",
		`^- \[[[:xdigit:]]{8}\]\s+yesterday\s+\[shareable\]\s+\[follow-up\]\s+Recent progress note$`,
	)
	assertLineMatches(
		t,
		plain,
		"Older coaching note",
		`^- \[[[:xdigit:]]{8}\]\s+29 Mar 2026\s+\[private\]\s+\[observation\]\s+Older coaching note$`,
	)
}

func TestWriteNoteSearchHuman_RenderPaths(t *testing.T) {
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    true,
		DateFormat: "02 Jan 2006",
	})
	cmd, out := newNoteRenderCmd(renderer)
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 31, 23, 59, 59, 0, time.UTC)
	result := &core.NoteSearchResult{
		Filters: core.NoteSearchFilters{
			Query:      "launch",
			PersonName: "Alex Chen",
			Label:      "promo",
			Category:   "win",
			Visibility: "shareable",
			From:       &from,
			To:         &to,
		},
		Notes: testNoteRecordViews([]*db.Note{
			{
				ID:         "a1b2c3d4-1111-2222-3333-444455556666",
				PersonName: "Alex Chen",
				Content:    "Launch prep is back on track",
				Category:   "win",
				Visibility: "shareable",
				CreatedAt:  now.AddDate(0, 0, -1),
			},
		}),
	}

	require.NoError(t, writeNoteSearchHuman(cmd, result, renderer, now))
	output := out.String()
	plain := stripANSI(output)

	assert.Contains(t, output, renderer.ColorCode("date"))
	assert.Contains(t, output, renderer.ColorCode("label"))
	assert.Contains(t, plain, "Search filters:")
	assert.Contains(
		t,
		plain,
		`query="launch", person=Alex Chen, label=promo, category=win, visibility=shareable, from=01 Jan 2026, to=31 Dec 2026`,
	)
	assertLineMatches(
		t,
		plain,
		"Launch prep is back on track",
		`^- \[[[:xdigit:]]{8}\]\s+yesterday\s+\[shareable\]\s+\[win\]\s+Launch prep is back on track$`,
	)
}

func TestWriteNoteHuman_UsesDetailViewLayoutAndOmitsEmptyFields(t *testing.T) {
	now := time.Date(2026, 4, 19, 9, 0, 0, 0, time.UTC)
	renderer := display.NewRenderer(config.Config{
		Color:      true,
		Unicode:    false,
		DateFormat: "2006-01-02",
	})
	cmd, out := newNoteRenderCmd(renderer)
	note := &db.Note{
		ID:         "a1b2c3d4-1111-2222-3333-444455556666",
		PersonName: "Alex Chen",
		Content:    "Full note body",
		Visibility: "private",
		CreatedAt:  now.AddDate(0, 0, -1),
	}

	require.NoError(t, writeNoteHuman(cmd, note, renderer, now))
	output := out.String()
	plain := stripANSI(output)

	assert.True(t, strings.HasPrefix(plain, display.PadRight("ID:", 12)+" "+note.ID+"\n"))
	assert.Contains(t, output, renderer.ColorCode("label"))
	assert.Contains(t, plain, display.PadRight("Person:", 12)+" Alex Chen")
	assert.Contains(t, plain, display.PadRight("Created:", 12)+" 2026-04-18 [yesterday]")
	assert.Contains(t, plain, display.PadRight("Visibility:", 12)+" private")
	assert.NotContains(t, plain, "Category:")
	assert.NotContains(t, plain, "Labels:")
	assert.NotContains(t, plain, "References:")
	assert.Contains(t, plain, "\n\nFull note body\n")
}

func addNoteForTest(t *testing.T, dir string, input core.AddNoteInput) *db.Note {
	t.Helper()

	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = conn.Close()
	})

	service := core.NewNoteService(
		db.NewPersonRepository(conn),
		db.NewNoteRepository(conn),
		core.NewInitiativeService(db.NewPersonRepository(conn), db.NewInitiativeRepository(conn)),
	)
	result, err := service.AddNote(context.Background(), input)
	require.NoError(t, err)
	return result.Note
}

func newNoteRenderCmd(renderer display.Renderer) (*cobra.Command, *bytes.Buffer) {
	out := new(bytes.Buffer)
	cmd := &cobra.Command{}
	cmd.SetOut(out)
	cmd.SetErr(new(bytes.Buffer))
	cmd.SetContext(context.WithValue(
		context.Background(),
		displayContextKey{},
		&commandRenderers{stdout: renderer, stderr: renderer},
	))
	return cmd, out
}
