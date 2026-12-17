package cli_test

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGrowthCLI_List_ShowsSeededDimensions(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Growth dimensions:")
	assert.Contains(t, stdout, "Technical Depth")
	assert.Contains(t, stdout, "Communication")
	assert.Contains(t, stdout, "Ownership & Delivery")
	assertGrowthLineMatches(
		t,
		stdout,
		"Technical Depth",
		`^- \[[[:xdigit:]]{8}\]\s+Technical Depth\s+scale 1-5\s+`+
			`1=Developing, 2=Building, 3=Proficient, 4=Advanced, 5=Leading$`,
	)
}

func TestGrowthCLI_HumanOutputShowsShortIDAndShortIDCommandsWork(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	require.NotEmpty(t, dims)
	dimID := dims[0]["id"].(string)
	shortID := dimID[:8]

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, shortID)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"growth", "update", shortID,
		"--name", "Technical Depth (revised)",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Growth dimension updated: "+shortID+" \"Technical Depth (revised)\"\n", stdout)

	stdout, stderr, err = runRootCmdWithOutput(dir,
		"growth", "assess", "alex",
		"--dimension", shortID,
		"--rating", "4",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Assessment recorded: "+shortID+" Alex Chen rating=4\n", stdout)
}

func TestGrowthCLI_List_JSON(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.Len(t, result, 5)
	assert.Equal(t, "Technical Depth", result[0]["name"])
}

func TestGrowthCLI_Add_Basic(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"growth", "add",
		"--name", "Risk Management",
		"--group", "Leadership",
		"--scale", "1:4",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Growth dimension created: \"Risk Management\"\n", stdout)
}

func TestGrowthCLI_Add_WithLabels(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"growth", "add",
		"--name", "Problem Solving",
		"--scale", "1:3",
		"--label", "1=Novice",
		"--label", "3=Expert",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.Equal(t, "Problem Solving", result["name"])
	labels, ok := result["labels"].([]any)
	require.True(t, ok)
	assert.Len(t, labels, 2)
}

func TestGrowthCLI_Add_InvalidScale(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "add",
		"--name", "Bad Dim",
		"--scale", "5:1",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "scale")
}

func TestGrowthCLI_Add_InvalidScaleFormat(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "add",
		"--name", "Bad Dim",
		"--scale", "notvalid",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "scale")
}

func TestGrowthCLI_Add_LabelOutOfRange(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "add",
		"--name", "Label Test",
		"--scale", "1:3",
		"--label", "5=TooHigh",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "label")
}

func TestGrowthCLI_Add_InvalidLabelFormat(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "add",
		"--name", "Label Test",
		"--scale", "1:3",
		"--label", "notanumber=oops",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "label")
}

func TestGrowthCLI_Update_Name(t *testing.T) {
	dir := initPersonDataDir(t)

	// Get an existing dimension id
	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)

	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	require.NotEmpty(t, dims)
	dimID, _ := dims[0]["id"].(string)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"growth", "update", dimID,
		"--name", "Technical Depth (revised)",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var updated map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &updated))
	assert.Equal(t, "Technical Depth (revised)", updated["name"])
}

func TestGrowthCLI_Update_ScaleAndLabels(t *testing.T) {
	dir := initPersonDataDir(t)

	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)

	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	require.NotEmpty(t, dims)
	dimID, _ := dims[0]["id"].(string)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"growth", "update", dimID,
		"--scale", "1:4",
		"--label", "1=Developing",
		"--label", "4=Leading",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var updated map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &updated))
	assert.Equal(t, float64(4), updated["scale_max"])
	labels, _ := updated["labels"].([]any)
	assert.Len(t, labels, 2)
}

func TestGrowthCLI_Update_NotFound(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "update", "no-such-id",
		"--name", "Whatever",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "not found")
}

func TestGrowthCLI_Delete_Unused(t *testing.T) {
	dir := initPersonDataDir(t)

	// Add a dimension first
	stdout, _, err := runRootCmdWithOutput(dir,
		"--json",
		"growth", "add",
		"--name", "Temp Dimension",
		"--scale", "1:5",
	)
	require.NoError(t, err)

	var created map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &created))
	dimID, _ := created["id"].(string)

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "delete", dimID)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Growth dimension deleted: "+dimID+"\n", stdout)
}

func TestGrowthCLI_Delete_NotFound(t *testing.T) {
	dir := initPersonDataDir(t)

	_, stderr, err := runRootCmdWithOutput(dir, "growth", "delete", "no-such-id")
	require.Error(t, err)
	assert.Contains(t, stderr, "not found")
}

func TestGrowthCLI_List_ShowsGroupAndScaleRange(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")

	// Add a dimension with a group
	require.NoError(t, runRootCmd(dir,
		"growth", "add",
		"--name", "Architecture Skills",
		"--group", "Technical",
		"--scale", "1:4",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "list")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Architecture Skills")
	assert.Contains(t, stdout, "Technical")
	assertGrowthLineMatches(
		t,
		stdout,
		"Architecture Skills",
		`^- \[[[:xdigit:]]{8}\]\s+Architecture Skills\s+scale 1-4\s+\[Technical\]$`,
	)
}

// ---- growth assess tests ----

func getFirstDimensionID(t *testing.T, dir string) string {
	t.Helper()
	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	require.NotEmpty(t, dims)
	id, _ := dims[0]["id"].(string)
	return id
}

func getDimensionIDsByName(t *testing.T, dir string) map[string]string {
	t.Helper()
	stdout, _, err := runRootCmdWithOutput(dir, "--json", "growth", "list")
	require.NoError(t, err)
	var dims []map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &dims))
	ids := make(map[string]string, len(dims))
	for _, dim := range dims {
		name, _ := dim["name"].(string)
		id, _ := dim["id"].(string)
		ids[name] = id
	}
	return ids
}

func TestGrowthCLI_Assess_Basic(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"growth", "assess", "alex",
		"--dimension", dimID,
		"--rating", "4",
		"--note", "Stronger architecture framing",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Assessment recorded: "+dimID[:8]+" Alex Chen rating=4\n", stdout)
}

func TestGrowthCLI_Assess_SelfSupported(t *testing.T) {
	dir := initPersonDataDir(t)
	dimID := getFirstDimensionID(t, dir)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"growth", "assess", "self",
		"--dimension", dimID,
		"--rating", "3",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Equal(t, "\u2713 Assessment recorded: "+dimID[:8]+" Test User rating=3\n", stdout)
}

func TestGrowthCLI_Assess_JSON(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)

	stdout, stderr, err := runRootCmdWithOutput(dir,
		"--json",
		"growth", "assess", "alex",
		"--dimension", dimID,
		"--rating", "4",
		"--note", "Good progress",
	)
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.NotEmpty(t, result["id"])
	assert.Equal(t, float64(4), result["rating"])
	assert.Equal(t, "Good progress", result["note"])
	assert.Equal(t, dimID, result["dimension_id"])
}

func TestGrowthCLI_Assess_RatingOutOfRange(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "assess", "alex",
		"--dimension", dimID,
		"--rating", "99",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "rating")
}

func TestGrowthCLI_Assess_DimensionNotFound(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "assess", "alex",
		"--dimension", "no-such-dim",
		"--rating", "3",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "dimension")
}

func TestGrowthCLI_Assess_PersonNotFound(t *testing.T) {
	dir := initPersonDataDir(t)
	dimID := getFirstDimensionID(t, dir)

	_, stderr, err := runRootCmdWithOutput(dir,
		"growth", "assess", "nobody",
		"--dimension", dimID,
		"--rating", "3",
	)
	require.Error(t, err)
	assert.Contains(t, stderr, "No person matched")
}

// ---- growth view tests ----

func TestGrowthCLI_View_ShowsLatestAndHistory(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)

	now := time.Now().UTC()
	recordGrowthAssessmentForTest(t, dir, "alex", dimID, 2, "Earlier baseline", now.AddDate(0, 0, -1))
	recordGrowthAssessmentForTest(t, dir, "alex", dimID, 4, "Much improved", now)

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "Growth Profile")
	assert.Contains(t, stdout, "LATEST ASSESSMENTS")
	assert.Contains(t, stdout, "HISTORY")
	assert.Contains(t, stdout, "████████░░  4/5  Advanced    today")
	assert.Contains(t, stdout, "████░░░░░░  2/5  Building    1 days ago")
	assert.Contains(t, stdout, "Much improved")
	assert.NotContains(t, stdout, "rating=4")
	assert.NotContains(t, stdout, now.Format("2006-01-02"))
}

func TestGrowthCLI_View_LatestAssessmentsUseRelativeDateWindow(t *testing.T) {
	runGrowthWithCLILocalClockLocation(t, "Pacific/Auckland", func() {
		dir := initPersonDataDir(t)
		writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")
		require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
		dims := getDimensionIDsByName(t, dir)
		now := time.Now().In(time.Local)

		recordGrowthAssessmentForTest(t, dir, "alex", dims["Technical Depth"], 4, "Today", now)
		recordGrowthAssessmentForTest(t, dir, "alex", dims["Communication"], 3, "Recent", now.AddDate(0, 0, -3))
		recordGrowthAssessmentForTest(t, dir, "alex", dims["Ownership & Delivery"], 2, "Older", now.AddDate(0, 0, -30))

		stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "view", "alex")
		require.NoError(t, err)
		assert.Empty(t, stderr)
		assert.Contains(t, stdout, "LATEST ASSESSMENTS")
		assert.Contains(t, stdout, `today  "Today"`)
		assert.Contains(t, stdout, `3 days ago  "Recent"`)
		assert.Contains(t, stdout, now.AddDate(0, 0, -30).Format("02 Jan 2006")+`  "Older"`)
	})
}

func TestGrowthCLI_View_RatingLabelsAlignDateColumn(t *testing.T) {
	tests := []struct {
		name    string
		unicode bool
	}{
		{name: "unicode progress bar", unicode: true},
		{name: "ascii progress bar", unicode: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := initPersonDataDir(t)
			writeStatusConfig(t, dir, fmt.Sprintf(
				"[display]\ncolor = false\nunicode = %t\ndate_format = \"02 Jan 2006\"\n",
				tc.unicode,
			))
			require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
			dims := getDimensionIDsByName(t, dir)
			now := time.Now()

			recordGrowthAssessmentForTest(t, dir, "alex", dims["Technical Depth"], 4, "", now)
			recordGrowthAssessmentForTest(t, dir, "alex", dims["Communication"], 1, "", now.Add(time.Millisecond))

			stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "view", "alex")
			require.NoError(t, err)
			assert.Empty(t, stderr)
			advancedLine := stripGrowthANSI(growthLineContaining(t, stdout, "Advanced"))
			developingLine := stripGrowthANSI(growthLineContaining(t, stdout, "Developing"))

			assert.Equal(t, strings.Index(advancedLine, "today"), strings.Index(developingLine, "today"))
		})
	}
}

func TestGrowthCLI_View_OmitsHistoryWhenEmpty(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = true\ndate_format = \"02 Jan 2006\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)
	recordGrowthAssessmentForTest(t, dir, "alex", dimID, 3, "", time.Now().UTC())

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "LATEST ASSESSMENTS")
	assert.NotContains(t, stdout, "HISTORY")
	assert.Contains(t, stdout, "██████░░░░  3/5  Proficient")
}

func TestGrowthCLI_View_DegradesWithoutColorOrUnicode(t *testing.T) {
	dir := initPersonDataDir(t)
	writeStatusConfig(t, dir, "[display]\ncolor = false\nunicode = false\ndate_format = \"2006-01-02\"\n")
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)
	recordGrowthAssessmentForTest(t, dir, "alex", dimID, 3, "", time.Now().UTC())

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, "######----  3/5  Proficient")
	assert.NotRegexp(t, regexp.MustCompile(`\x1b\[[0-9;]*m`), stdout)
}

func TestGrowthCLI_View_JSON(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))
	dimID := getFirstDimensionID(t, dir)

	require.NoError(t, runRootCmd(dir,
		"growth", "assess", "alex",
		"--dimension", dimID, "--rating", "3",
	))

	stdout, stderr, err := runRootCmdWithOutput(dir, "--json", "growth", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)

	var result map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &result))
	assert.NotEmpty(t, result["person_id"])
	latest, ok := result["latest"].([]any)
	require.True(t, ok)
	require.Len(t, latest, 1)
	latestAssessment, ok := latest[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, float64(3), latestAssessment["rating"])
	assert.NotContains(t, stdout, "######")
	assert.NotContains(t, stdout, "████")
}

func TestGrowthCLI_View_NoAssessments(t *testing.T) {
	dir := initPersonDataDir(t)
	require.NoError(t, runRootCmd(dir, "person", "add", "--name", "Alex Chen"))

	stdout, stderr, err := runRootCmdWithOutput(dir, "growth", "view", "alex")
	require.NoError(t, err)
	assert.Empty(t, stderr)
	assert.Contains(
		t,
		stdout,
		"● No growth assessments for Alex Chen. Record one: whet growth assess \"Alex Chen\" --dimension ... --rating ...",
	)
}

func recordGrowthAssessmentForTest(
	t *testing.T,
	dir string,
	personRef string,
	dimID string,
	rating int,
	note string,
	date time.Time,
) {
	t.Helper()

	conn, err := db.Open(filepath.Join(dir, "whet.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = conn.Close()
	})

	person, err := core.NewPersonService(db.NewPersonRepository(conn)).
		ResolvePerson(context.Background(), personRef)
	require.NoError(t, err)

	_, err = core.NewGrowthService(db.NewGrowthRepository(conn)).
		RecordAssessment(context.Background(), core.RecordAssessmentInput{
			PersonID:    person.ID,
			DimensionID: dimID,
			Rating:      rating,
			Note:        note,
			Date:        date,
		})
	require.NoError(t, err)
}

func assertGrowthLineMatches(t *testing.T, output string, needle string, pattern string) {
	t.Helper()

	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, needle) {
			assert.Regexp(t, regexp.MustCompile(pattern), line)
			return
		}
	}
	require.Failf(t, "line not found", "missing line containing %q in output:\n%s", needle, output)
}

func growthLineContaining(t *testing.T, output string, needle string) string {
	t.Helper()

	for _, line := range strings.Split(strings.TrimRight(output, "\n"), "\n") {
		if strings.Contains(line, needle) {
			return line
		}
	}

	require.Failf(t, "line not found", "missing line containing %q in output:\n%s", needle, output)
	return ""
}

func stripGrowthANSI(value string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(value, "")
}

func runGrowthWithCLILocalClockLocation(t *testing.T, name string, fn func()) {
	t.Helper()

	loc, err := time.LoadLocation(name)
	require.NoError(t, err)
	t.Setenv("TZ", name)
	priorLocal := time.Local
	time.Local = loc
	t.Cleanup(func() { time.Local = priorLocal })
	fn()
}
