package cli

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"

	"github.com/mbell-nzl/whet/internal/core"
	"github.com/mbell-nzl/whet/internal/db"
	"github.com/mbell-nzl/whet/internal/display"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWritePrepHumanColorizedTopBorderMatchesPlainWidth(t *testing.T) {
	summary := &core.PrepSummary{
		Person:       testPersonRecordView(&db.Person{Name: "Alex Chen"}),
		Relationship: "report",
	}

	plainOutput := renderPrepForTest(t, summary, display.Renderer{
		Color:      false,
		Unicode:    true,
		DateFormat: "2006-01-02",
	})
	colorOutput := renderPrepForTest(t, summary, display.Renderer{
		Color:      true,
		Unicode:    true,
		DateFormat: "2006-01-02",
	})

	plainTopBorder := strings.Split(strings.TrimRight(plainOutput, "\n"), "\n")[0]
	colorTopBorder := strings.Split(strings.TrimRight(colorOutput, "\n"), "\n")[0]
	assert.Equal(t, plainTopBorder, stripPrepANSI(colorTopBorder))
	assert.Contains(t, colorTopBorder, "\033[1;36mAlex Chen\033[0m")
}

func renderPrepForTest(
	t *testing.T,
	summary *core.PrepSummary,
	renderer display.Renderer,
) string {
	t.Helper()

	renderers := commandRenderers{stdout: renderer, stderr: renderer}
	cmd := &cobra.Command{Use: "prep"}
	out := new(bytes.Buffer)
	cmd.SetOut(out)
	cmd.SetContext(context.WithValue(context.Background(), displayContextKey{}, &renderers))

	require.NoError(t, writePrepHuman(cmd, summary, nil))
	return out.String()
}

func stripPrepANSI(value string) string {
	return regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(value, "")
}
