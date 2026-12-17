package markdown

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseNotesImport_SplitsDateHeadingsBulletsAndParagraphs(t *testing.T) {
	modifiedAt := time.Date(2026, time.April, 5, 12, 0, 0, 0, time.UTC)

	result, err := ParseNotesImport(`
## 2025-03-15
- First bullet
- Second bullet

Paragraph note.

## 16/03/2025
Another paragraph.

## March 17, 2025
Final paragraph.

## 18 March 2025
* Wrapped up planning
`, modifiedAt)
	require.NoError(t, err)
	require.Empty(t, result.Warnings)
	require.Len(t, result.Notes, 6)

	assert.Equal(t, "First bullet", result.Notes[0].Content)
	assert.Equal(t, "Second bullet", result.Notes[1].Content)
	assert.Equal(t, "Paragraph note.", result.Notes[2].Content)
	assert.Equal(t, "Another paragraph.", result.Notes[3].Content)
	assert.Equal(t, "Final paragraph.", result.Notes[4].Content)
	assert.Equal(t, "Wrapped up planning", result.Notes[5].Content)
	assert.Equal(t, time.Date(2025, time.March, 15, 0, 0, 0, 0, time.UTC), result.Notes[0].Date)
	assert.Equal(t, time.Date(2025, time.March, 18, 0, 0, 0, 0, time.UTC), result.Notes[5].Date)
}

func TestParseNotesImport_UnparseableHeadingFallsBackToModifiedDate(t *testing.T) {
	modifiedAt := time.Date(2026, time.April, 5, 12, 0, 0, 0, time.UTC)

	result, err := ParseNotesImport(`
## Later
- **Need** to follow up
- Capture [link](https://example.com)
`, modifiedAt)
	require.NoError(t, err)
	require.Len(t, result.Warnings, 1)
	require.Len(t, result.Notes, 1)

	assert.Contains(t, result.Warnings[0], "Later")
	assert.Equal(t, modifiedAt, result.Notes[0].Date)
	assert.Equal(t, "Need to follow up\n\nCapture link", result.Notes[0].Content)
	assert.Equal(t, "Later", result.Notes[0].SourceHeading)
}

func TestParseNotesImport_NoRecognizedHeadingsFallsBackToWholeFile(t *testing.T) {
	modifiedAt := time.Date(2026, time.April, 5, 12, 0, 0, 0, time.UTC)

	result, err := ParseNotesImport(`# Notes

Met with Alex about the launch.

- Follow up on staffing
`, modifiedAt)
	require.NoError(t, err)
	require.Len(t, result.Warnings, 1)
	require.Len(t, result.Notes, 1)

	assert.Contains(t, result.Warnings[0], "no recognizable")
	assert.Equal(t, modifiedAt, result.Notes[0].Date)
	assert.Equal(t, "Notes\n\nMet with Alex about the launch.\n\nFollow up on staffing", result.Notes[0].Content)
	assert.Empty(t, result.Notes[0].SourceHeading)
}
